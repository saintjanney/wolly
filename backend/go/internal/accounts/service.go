package accounts

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type Registration struct {
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	DateOfBirth  string `json:"dateOfBirth"`
	Email        string `json:"email"`
	PhoneNumber  string `json:"phoneNumber,omitempty"`
	PhoneCountry string `json:"phoneCountry,omitempty"`
}
type Account struct {
	ID              string `json:"id"`
	FirstName       string `json:"firstName"`
	LastName        string `json:"lastName"`
	DateOfBirth     string `json:"dateOfBirth"`
	Email           string `json:"email"`
	PhoneNumber     string `json:"phoneNumber"`
	PhoneCountry    string `json:"phoneCountry"`
	EmailVerified   bool   `json:"emailVerified"`
	AccountID       string `json:"accountId"`
	ReaderProfileID string `json:"readerProfileId"`
	CreatorEnabled  bool   `json:"creatorEnabled"`
}
type Challenge struct {
	ID        string `json:"challengeId"`
	ExpiresIn int    `json:"expiresInSeconds"`
}
type Fault struct {
	Status  int
	Code    string
	Message string
}

func (f *Fault) Error() string                    { return f.Code }
func fail(status int, code, message string) error { return &Fault{status, code, message} }

var invalidOTP = &Fault{422, "invalid_otp", "The code is incorrect or no longer available. Try again or request a new code."}

type Sender interface {
	Send(context.Context, string, string, string) error
}
type Service struct {
	db          *sql.DB
	key         []byte
	sender      Sender
	now         func() time.Time
	staffOrigin string
}

func New(db *sql.DB, key []byte, sender Sender) (*Service, error) {
	if len(key) < 32 || sender == nil {
		return nil, errors.New("account service requires a secret of at least 32 bytes and an email sender")
	}
	return &Service{db: db, key: append([]byte(nil), key...), sender: sender, now: time.Now}, nil
}
func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(78239421)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS accounts; CREATE TABLE IF NOT EXISTS accounts.schema_migrations(version integer PRIMARY KEY, checksum text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	files, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return err
	}
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		prefix, _, _ := strings.Cut(file.Name(), "_")
		version, err := strconv.Atoi(prefix)
		if err != nil {
			return err
		}
		migration, err := migrationFiles.ReadFile("migrations/" + file.Name())
		if err != nil {
			return err
		}
		checksum := fmt.Sprintf("%x", sha256.Sum256(migration))
		var applied string
		err = tx.QueryRowContext(ctx, "SELECT checksum FROM accounts.schema_migrations WHERE version=$1", version).Scan(&applied)
		if err == nil {
			if applied != checksum {
				return errors.New("applied accounts migration checksum differs")
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(migration)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO accounts.schema_migrations(version,checksum) VALUES($1,$2)", version, checksum); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func randomID() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func (s *Service) digest(text string) string {
	h := hmac.New(sha256.New, s.key)
	h.Write([]byte(text))
	return hex.EncodeToString(h.Sum(nil))
}
func normalizeEmail(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	a, err := mail.ParseAddress(value)
	if err != nil || a.Address != value || len(value) > 254 || !strings.Contains(value, ".") {
		return "", fail(422, "invalid_email", "Enter a valid email address.")
	}
	return value, nil
}
func (s *Service) validate(r *Registration) error {
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)
	if r.FirstName == "" || r.LastName == "" || len(r.FirstName) > 200 || len(r.LastName) > 200 {
		return fail(422, "invalid_name", "First and last name are required (maximum 200 bytes each).")
	}
	dob, err := time.Parse("2006-01-02", r.DateOfBirth)
	if err != nil || !dob.Before(s.now()) || dob.Before(s.now().AddDate(-130, 0, 0)) {
		return fail(422, "invalid_date_of_birth", "Enter a valid date of birth in YYYY-MM-DD format.")
	}
	r.Email, err = normalizeEmail(r.Email)
	if err != nil {
		return err
	}
	r.PhoneNumber = strings.TrimSpace(r.PhoneNumber)
	r.PhoneCountry = strings.ToUpper(strings.TrimSpace(r.PhoneCountry))
	countries := " AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW "
	if r.PhoneNumber != "" {
		if !regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`).MatchString(r.PhoneNumber) || !strings.Contains(countries, " "+r.PhoneCountry+" ") || len(r.PhoneCountry) != 2 {
			return fail(422, "invalid_phone", "Use an international phone number (+country code) and a valid two-letter phone country.")
		}
	} else if r.PhoneCountry != "" {
		return fail(422, "invalid_phone", "Provide a phone number with its country, or leave both empty.")
	}
	return nil
}
func (s *Service) encrypt(body string) ([]byte, error) {
	key := sha256.Sum256(append([]byte("email-outbox:"), s.key...))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	n := make([]byte, g.NonceSize())
	if _, err = rand.Read(n); err != nil {
		return nil, err
	}
	return g.Seal(n, n, []byte(body), nil), nil
}
func (s *Service) decrypt(body []byte) (string, error) {
	key := sha256.Sum256(append([]byte("email-outbox:"), s.key...))
	block, _ := aes.NewCipher(key[:])
	g, _ := cipher.NewGCM(block)
	if len(body) < g.NonceSize() {
		return "", errors.New("invalid encrypted email")
	}
	p, err := g.Open(nil, body[:g.NonceSize()], body[g.NonceSize():], nil)
	return string(p), err
}
func (s *Service) Register(ctx context.Context, r Registration, ip string) (Challenge, error) {
	if err := s.validate(&r); err != nil {
		return Challenge{}, err
	}
	return s.issue(ctx, r, "register", ip)
}
func (s *Service) Login(ctx context.Context, email, ip string) (Challenge, error) {
	e, err := normalizeEmail(email)
	if err != nil {
		return Challenge{}, err
	}
	return s.issue(ctx, Registration{Email: e}, "login", ip)
}
func (s *Service) issue(ctx context.Context, r Registration, purpose, ip string) (Challenge, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Challenge{}, err
	}
	defer tx.Rollback()
	// All issuance for the same email/IP serializes, including concurrent processes.
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "ip:"+ip); err != nil {
		return Challenge{}, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "email:"+r.Email); err != nil {
		return Challenge{}, err
	}
	var recent, emailCount, ipCount int
	err = tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE email=$1 AND created_at>$3::timestamptz-interval '60 seconds'),count(*) FILTER (WHERE email=$1),count(*) FILTER (WHERE source_ip=$2) FROM accounts.challenges WHERE created_at>$3::timestamptz-interval '1 hour'`, r.Email, ip, s.now()).Scan(&recent, &emailCount, &ipCount)
	if err != nil {
		return Challenge{}, err
	}
	if recent > 0 || emailCount >= 5 || ipCount >= 30 {
		return Challenge{}, fail(429, "rate_limited", "Wait before requesting another email code.")
	}
	var exists bool
	if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts.users WHERE email=$1)", r.Email).Scan(&exists); err != nil {
		return Challenge{}, err
	}
	var enabled bool
	if exists {
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts.users u JOIN accounts.personal_accounts a ON a.user_id=u.id WHERE u.email=$1 AND a.enabled)", r.Email).Scan(&enabled); err != nil {
			return Challenge{}, err
		}
	}
	eligible := (purpose == "register" && !exists) || (purpose == "login" && enabled)
	id := randomID()
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return Challenge{}, err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	details, _ := json.Marshal(r)
	created := s.now()
	expiry := created.Add(10 * time.Minute)
	if _, err = tx.ExecContext(ctx, "UPDATE accounts.challenges SET consumed=true WHERE email=$1 AND NOT consumed", r.Email); err != nil {
		return Challenge{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO accounts.challenges(id,email,purpose,details,digest,expires_at,source_ip,consumed,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id, r.Email, purpose, string(details), s.digest("otp:"+id+":"+code), expiry, ip, !eligible, created); err != nil {
		return Challenge{}, err
	}
	if eligible {
		body, err := s.encrypt(emailWithCreationTime("Your Wolly verification code is "+code+". It expires in 10 minutes. If you did not request this, ignore this email.", created, expiry))
		if err != nil {
			return Challenge{}, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO accounts.email_outbox(id,email,encrypted_body,expires_at) VALUES($1,$2,$3,$4)`, id, r.Email, body, expiry); err != nil {
			return Challenge{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Challenge{}, err
	}
	return Challenge{id, 600}, nil
}
func (s *Service) Resend(ctx context.Context, id, ip string) (Challenge, error) {
	var data []byte
	var purpose string
	if err := s.db.QueryRowContext(ctx, "SELECT details,purpose FROM accounts.challenges WHERE id=$1", id).Scan(&data, &purpose); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Challenge{}, invalidOTP
		}
		return Challenge{}, err
	}
	var r Registration
	if err := json.Unmarshal(data, &r); err != nil {
		return Challenge{}, err
	}
	return s.issue(ctx, r, purpose, ip)
}
func (s *Service) Verify(ctx context.Context, id, code string) (Account, string, error) {
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
		return Account{}, "", invalidOTP
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Account{}, "", err
	}
	defer tx.Rollback()
	// Follow the same email -> challenge -> account lock order as issuance and staff disable.
	var lockEmail string
	err = tx.QueryRowContext(ctx, "SELECT email FROM accounts.challenges WHERE id=$1", id).Scan(&lockEmail)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, "", invalidOTP
	}
	if err != nil {
		return Account{}, "", err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "email:"+lockEmail); err != nil {
		return Account{}, "", err
	}
	var email, purpose, digest string
	var details []byte
	var expires time.Time
	var attempts int
	var consumed bool
	err = tx.QueryRowContext(ctx, `SELECT email,purpose,details,digest,expires_at,attempts,consumed FROM accounts.challenges WHERE id=$1 FOR UPDATE`, id).Scan(&email, &purpose, &details, &digest, &expires, &attempts, &consumed)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, "", invalidOTP
	}
	if err != nil {
		return Account{}, "", err
	}
	if !expires.After(s.now()) {
		return Account{}, "", fail(422, "otp_expired", "Your code has expired. Request a new code for the same email address.")
	}
	if attempts >= 5 {
		return Account{}, "", fail(422, "otp_attempts_exceeded", "Too many incorrect codes. Request a new code.")
	}
	// Ineligible and consumed challenges share retry/expiry responses with active ones.
	// A caller cannot probe account existence through recovery errors.
	if consumed || !hmac.Equal([]byte(digest), []byte(s.digest("otp:"+id+":"+code))) {
		if _, err = tx.ExecContext(ctx, "UPDATE accounts.challenges SET attempts=attempts+1 WHERE id=$1", id); err != nil {
			return Account{}, "", err
		}
		if err = tx.Commit(); err != nil {
			return Account{}, "", err
		}
		if attempts+1 >= 5 {
			return Account{}, "", fail(422, "otp_attempts_exceeded", "Too many incorrect codes. Request a new code.")
		}
		return Account{}, "", invalidOTP
	}
	var uid string
	if purpose == "register" {
		var r Registration
		if err = json.Unmarshal(details, &r); err != nil {
			return Account{}, "", err
		}
		uid = randomID()
		if _, err = tx.ExecContext(ctx, `INSERT INTO accounts.users(id,first_name,last_name,date_of_birth,email,phone_number,phone_country,verified_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(email) DO NOTHING`, uid, r.FirstName, r.LastName, r.DateOfBirth, email, r.PhoneNumber, r.PhoneCountry, s.now()); err != nil {
			return Account{}, "", err
		}
		if err = tx.QueryRowContext(ctx, "SELECT id FROM accounts.users WHERE email=$1", email).Scan(&uid); err != nil {
			return Account{}, "", err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO accounts.personal_accounts(id,user_id) VALUES($1,$2) ON CONFLICT(user_id) DO NOTHING", randomID(), uid); err != nil {
			return Account{}, "", err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO accounts.reader_profiles(id,account_id,display_name) SELECT $1,id,$2 FROM accounts.personal_accounts WHERE user_id=$3 ON CONFLICT(account_id) DO NOTHING", randomID(), r.FirstName, uid); err != nil {
			return Account{}, "", err
		}
	} else {
		if err = tx.QueryRowContext(ctx, "SELECT id FROM accounts.users WHERE email=$1", email).Scan(&uid); err != nil {
			return Account{}, "", err
		}
	}
	var enabled bool
	if err = tx.QueryRowContext(ctx, "SELECT enabled FROM accounts.personal_accounts WHERE user_id=$1 FOR SHARE", uid).Scan(&enabled); err != nil {
		return Account{}, "", err
	}
	if !enabled {
		return Account{}, "", invalidOTP
	}
	token := randomID()
	if _, err = tx.ExecContext(ctx, "INSERT INTO accounts.sessions(digest,user_id,expires_at) VALUES($1,$2,$3)", s.digest("session:"+token), uid, s.now().Add(8*time.Hour)); err != nil {
		return Account{}, "", err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE accounts.challenges SET consumed=true WHERE id=$1", id); err != nil {
		return Account{}, "", err
	}
	if err = tx.Commit(); err != nil {
		return Account{}, "", err
	}
	a, err := s.Current(ctx, token)
	return a, token, err
}
func (s *Service) Current(ctx context.Context, token string) (Account, error) {
	var a Account
	err := s.db.QueryRowContext(ctx, `SELECT u.id,u.first_name,u.last_name,to_char(u.date_of_birth,'YYYY-MM-DD'),u.email,u.phone_number,u.phone_country,a.id,p.id,a.creator_enabled FROM accounts.sessions s JOIN accounts.users u ON u.id=s.user_id JOIN accounts.personal_accounts a ON a.user_id=u.id JOIN accounts.reader_profiles p ON p.account_id=a.id WHERE s.digest=$1 AND s.expires_at>$2 AND a.enabled`, s.digest("session:"+token), s.now()).Scan(&a.ID, &a.FirstName, &a.LastName, &a.DateOfBirth, &a.Email, &a.PhoneNumber, &a.PhoneCountry, &a.AccountID, &a.ReaderProfileID, &a.CreatorEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, fail(401, "unauthenticated", "Sign in to access your account.")
	}
	a.EmailVerified = err == nil
	return a, err
}
func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM accounts.sessions WHERE digest=$1", s.digest("session:"+token))
	return err
}

// Dispatch claims a durable email with a lease. Provider delivery can repeat after an ambiguous failure.
func (s *Service) Dispatch(ctx context.Context) error {
	var id, email string
	var encrypted []byte
	err := s.db.QueryRowContext(ctx, `UPDATE accounts.email_outbox SET lease_until=now()+interval '60 seconds',attempts=attempts+1 WHERE id=(SELECT o.id FROM accounts.email_outbox o JOIN accounts.challenges c ON c.id=o.id WHERE NOT o.delivered AND NOT c.consumed AND o.expires_at>now() AND o.attempts<5 AND (o.lease_until IS NULL OR o.lease_until<now()) ORDER BY c.created_at FOR UPDATE OF o SKIP LOCKED LIMIT 1) RETURNING id,email,encrypted_body`).Scan(&id, &email, &encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return s.dispatchStaff(ctx)
	}
	if err != nil {
		return err
	}
	body, err := s.decrypt(encrypted)
	if err != nil {
		return err
	}
	if err = s.sender.Send(ctx, id, email, body); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE accounts.email_outbox SET delivered=true,encrypted_body='' WHERE id=$1", id)
	if err != nil {
		return err
	}
	return s.dispatchStaff(ctx)
}
