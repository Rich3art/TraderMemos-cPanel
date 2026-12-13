package auth

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/pquerna/otp/totp"
	"github.com/tradermemos/api/internal/store"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrPasswordTooShort   = errors.New("password too short")
	ErrRegistrationClosed = errors.New("registration closed")
	ErrSetupComplete      = errors.New("setup already complete")
	// ErrSessionReplaced means a newer sign-in elsewhere took over the account.
	ErrSessionReplaced = errors.New("signed in on another device")
)

type Service struct {
	q                 store.Querier
	jwt               *JWT
	allowRegistration bool
}

func NewService(q store.Querier, jwt *JWT, allowRegistration bool) *Service {
	return &Service{q: q, jwt: jwt, allowRegistration: allowRegistration}
}

type Tokens struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

func (s *Service) CountUsers(ctx context.Context) (int64, error) {
	return s.q.CountUsers(ctx)
}

func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	n, err := s.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	return n == 0, nil
}

func (s *Service) RegistrationOpen(ctx context.Context) (bool, error) {
	n, err := s.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil // first user must use /setup
	}
	return s.allowRegistration, nil
}

func (s *Service) Register(ctx context.Context, email, password string) (store.User, error) {
	open, err := s.RegistrationOpen(ctx)
	if err != nil {
		return store.User{}, err
	}
	if !open {
		return store.User{}, ErrRegistrationClosed
	}
	return s.createUser(ctx, email, password, false, false)
}

// CreateUserCLI creates a user bypassing the registration-open gate (ops / CLI).
// The first user is always created as admin.
func (s *Service) CreateUserCLI(ctx context.Context, email, password string) (store.User, error) {
	n, err := s.CountUsers(ctx)
	if err != nil {
		return store.User{}, err
	}
	return s.createUser(ctx, email, password, n == 0, true)
}

// CompleteSetup creates the first owner account. Only succeeds when no users exist.
func (s *Service) CompleteSetup(ctx context.Context, email, password string) (store.User, Tokens, error) {
	needs, err := s.NeedsSetup(ctx)
	if err != nil {
		return store.User{}, Tokens{}, err
	}
	if !needs {
		return store.User{}, Tokens{}, ErrSetupComplete
	}
	u, err := s.createUser(ctx, email, password, true, true)
	if err != nil {
		return store.User{}, Tokens{}, err
	}
	toks, err := s.signIn(ctx, u)
	if err != nil {
		return store.User{}, Tokens{}, err
	}
	return u, toks, nil
}

func (s *Service) createUser(ctx context.Context, email, password string, isAdmin bool, emailVerified bool) (store.User, error) {
	if err := ValidatePassword(password); err != nil {
		return store.User{}, err
	}
	h, err := HashPassword(password)
	if err != nil {
		return store.User{}, err
	}
	admin := int64(0)
	if isAdmin {
		admin = 1
	}
	verified := int64(0)
	if emailVerified {
		verified = 1
	}
	u, err := s.q.CreateUser(ctx, store.CreateUserParams{
		ID:            uuid.New().String(),
		Email:         email,
		PasswordHash:  h,
		IsAdmin:       admin,
		EmailVerified: verified,
	})
	if err != nil {
		return store.User{}, err
	}
	if err := store.SeedDefaultSetups(ctx, s.q, u.ID); err != nil {
		return store.User{}, err
	}
	return u, nil
}

// Login checks the password and, when the account has an authenticator, the
// code. `totpCode` is empty on the first leg of a two-step sign-in: the caller
// gets ErrTotpRequired and asks for it.
//
// The password is verified *before* the code so a wrong password never reveals
// whether an account has a second factor.
func (s *Service) Login(ctx context.Context, email, password, totpCode string) (Tokens, store.User, error) {
	u, err := s.q.GetUserByEmail(ctx, email)
	if err != nil || !VerifyPassword(u.PasswordHash, password) {
		return Tokens{}, store.User{}, ErrInvalidCredentials
	}
	if TotpEnabled(u) {
		if totpCode == "" {
			return Tokens{}, store.User{}, ErrTotpRequired
		}
		if !totp.Validate(totpCode, u.TotpSecret.String) {
			return Tokens{}, store.User{}, ErrTotpInvalid
		}
	}
	toks, err := s.signIn(ctx, u)
	if err != nil {
		return Tokens{}, store.User{}, err
	}
	return toks, u, nil
}

func (s *Service) Refresh(ctx context.Context, refresh string) (Tokens, error) {
	uid, pv, err := s.jwt.ParseWithVersion(refresh, TokenRefresh)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	u, err := s.q.GetUserByID(ctx, uid)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	// A changed password changes the hash, so a token minted against the old
	// one no longer matches — that is what signs other devices out. Tokens
	// predating the claim carry an empty `pv` and are grandfathered rather
	// than rejected, so deploying this does not log everyone out.
	if pv != "" && pv != PasswordFingerprint(u.PasswordHash) {
		return Tokens{}, ErrInvalidCredentials
	}
	sid, err := currentSession(ctx, s.q, uid)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	if sid != "" && sid != s.jwt.SessionID(refresh) {
		return Tokens{}, ErrSessionReplaced
	}
	return s.mint(uid, u.PasswordHash, sid), nil
}

// ChangePassword re-hashes after checking the current one. The new hash gives
// every existing refresh token a stale fingerprint, so other sessions die at
// their next refresh; the access token already in flight survives its 15
// minutes, which is the usual bearer-token tradeoff.
func (s *Service) ChangePassword(ctx context.Context, uid, current, next string) (Tokens, error) {
	u, err := s.q.GetUserByID(ctx, uid)
	if err != nil {
		return Tokens{}, ErrInvalidCredentials
	}
	if !VerifyPassword(u.PasswordHash, current) {
		return Tokens{}, ErrInvalidCredentials
	}
	if err := ValidatePassword(next); err != nil {
		return Tokens{}, err
	}
	h, err := HashPassword(next)
	if err != nil {
		return Tokens{}, err
	}
	updated, err := s.q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{
		PasswordHash: h,
		ID:           uid,
	})
	if err != nil {
		return Tokens{}, err
	}
	// Hand back a fresh pair so the caller who changed the password is not
	// signed out along with everyone else.
	sid, err := currentSession(ctx, s.q, uid)
	if err != nil {
		return Tokens{}, err
	}
	return s.mint(updated.ID, updated.PasswordHash, sid), nil
}

// CreateUserAsAdmin creates a user on the owner's behalf. Unlike Register it
// ignores the registration-open gate — an owner inviting someone is a
// deliberate act, not the open sign-up that gate exists to keep shut.
func (s *Service) CreateUserAsAdmin(ctx context.Context, email, password string, isAdmin bool) (store.User, error) {
	return s.createUser(ctx, email, password, isAdmin, true)
}

// ResetPasswordAsAdmin sets a password without knowing the current one — the
// owner's answer to a locked-out user. Like ChangePassword it invalidates that
// user's refresh tokens (the `pv` fingerprint moves), but it mints nothing:
// whoever ran this is not the account holder.
func (s *Service) ResetPasswordAsAdmin(ctx context.Context, uid, next string) error {
	if _, err := s.q.GetUserByID(ctx, uid); err != nil {
		return err
	}
	if err := ValidatePassword(next); err != nil {
		return err
	}
	h, err := HashPassword(next)
	if err != nil {
		return err
	}
	_, err = s.q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{PasswordHash: h, ID: uid})
	return err
}

// Me returns the signed-in user for the profile endpoint.
func (s *Service) Me(ctx context.Context, uid string) (store.User, error) {
	return s.q.GetUserByID(ctx, uid)
}

// MintForUser signs a user in after an external identity check (Google).
func (s *Service) MintForUser(ctx context.Context, u store.User) (Tokens, error) {
	return s.signIn(ctx, u)
}

// signIn starts a new session, which signs out every other device.
func (s *Service) signIn(ctx context.Context, u store.User) (Tokens, error) {
	sid := ""
	if ss, ok := s.q.(store.SessionStore); ok {
		sid = uuid.New().String()
		if err := ss.SetUserSessionID(ctx, u.ID, sid); err != nil {
			return Tokens{}, err
		}
	}
	return s.mint(u.ID, u.PasswordHash, sid), nil
}

func currentSession(ctx context.Context, q any, uid string) (string, error) {
	ss, ok := q.(store.SessionStore)
	if !ok {
		return "", nil
	}
	return ss.UserSessionID(ctx, uid)
}

func (s *Service) mint(uid, passwordHash, sid string) Tokens {
	pv := PasswordFingerprint(passwordHash)
	access, _ := s.jwt.MintSession(uid, 15*time.Minute, TokenAccess, pv, sid)
	refresh, _ := s.jwt.MintSession(uid, 30*24*time.Hour, TokenRefresh, pv, sid)
	return Tokens{Access: access, Refresh: refresh}
}
