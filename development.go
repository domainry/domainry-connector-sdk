package connector

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// DevelopmentProjection is request-local. It never becomes a provider parameter.
type DevelopmentProjection struct {
	Object, Action, Record string
	Version                int64
	Fields                 map[string]any
}
type projectionKey struct{}

func WithDevelopmentProjection(ctx context.Context, p DevelopmentProjection) (context.Context, error) {
	raw, err := json.Marshal(p)
	if err != nil || len(raw) > 16384 || p.Action == "" || p.Object == "" || len(p.Fields) > 32 || p.Version < 0 {
		return ctx, errors.New("invalid development projection")
	}
	for _, v := range p.Fields {
		switch x := v.(type) {
		case string:
			if len(x) > 512 {
				return ctx, errors.New("oversized field")
			}
		case bool, int, int64, float64, json.Number:
		default:
			return ctx, errors.New("non scalar development field")
		}
	}
	return context.WithValue(ctx, projectionKey{}, string(raw)), nil
}
func DevelopmentProjectionFromContext(ctx context.Context) (p DevelopmentProjection, ok bool) {
	raw, ok := ctx.Value(projectionKey{}).(string)
	return p, ok && json.Unmarshal([]byte(raw), &p) == nil
}

// DevelopmentTarget authorizes a short-lived selection from a permission-filtered
// server query. Tokens are local to the process serving the offline application.
type DevelopmentTarget struct {
	Tenant, Actor, Connection, Object, Record, Label string
	Fields                                           map[string]any `json:"fields,omitempty"`
	Version, Expires                                 int64
}

var targetCipher = func() cipher.AEAD {
	key := make([]byte, 32)
	rand.Read(key)
	b, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	a, err := cipher.NewGCMWithRandomNonce(b)
	if err != nil {
		panic(err)
	}
	return a
}()

func (t DevelopmentTarget) Token() string {
	t.Expires = time.Now().Add(5 * time.Minute).Unix()
	raw, _ := json.Marshal(t)
	return base64.RawURLEncoding.EncodeToString(targetCipher.Seal(nil, nil, raw, nil))
}
func ResolveDevelopmentTarget(token, tenant, actor, connection string) (DevelopmentTarget, error) {
	var t DevelopmentTarget
	if len(token) <= 4096 {
		if raw, e := base64.RawURLEncoding.DecodeString(token); e == nil {
			if body, e := targetCipher.Open(nil, nil, raw, nil); e == nil && json.Unmarshal(body, &t) == nil && validDevelopmentFields(t.Fields) && tenant != "" && actor != "" && connection != "" && t.Tenant == tenant && t.Actor == actor && t.Connection == connection && t.Record != "" && t.Object != "" && t.Expires > time.Now().Unix() {
				return t, nil
			}
		}
	}
	return DevelopmentTarget{}, errors.New("invalid development target")
}

func validDevelopmentFields(fields map[string]any) bool {
	if len(fields) > 64 {
		return false
	}
	for key, value := range fields {
		if key == "" || len(key) > 128 {
			return false
		}
		switch value := value.(type) {
		case string:
			if len(value) > 1024 {
				return false
			}
		case bool, int, int64, float64, json.Number:
		default:
			return false
		}
	}
	return true
}

// ExternalReference fits exact JSON integers and never exposes the business key.
func (t DevelopmentTarget) ExternalReference() string {
	raw, _ := json.Marshal([]string{t.Tenant, t.Connection, t.Object, t.Record})
	h := sha256.Sum256(raw)
	return strconv.FormatUint(10000000000+binary.BigEndian.Uint64(h[:8])%90000000000, 10)
}
