// Package updatekey is the text form of the keys that sign an app's updates on the direct channel: nsgo keygen prints a pair, nsgo.yaml's updates.key holds the public key and NSGO_UPDATES_KEY the secret one, with which nsgo build signs the release's update manifest and each installer its legacy appcasts offer.
//
// A key is Ed25519, whose public key is the base64 of its 32 bytes, as Sparkle's SUPublicEDKey is, and whose secret key is the base64 of its 32-byte seed; or a hybrid of ML-DSA-65 and Ed25519 (nsgo keygen -hybrid), written as "mldsa65-ed25519:" and the base64 of the ML-DSA-65 key's bytes, its encoding or its seed, followed by the Ed25519 key's. A hybrid signature holds both signatures, and verifies only when both do. The tool links it, so it uses the standard library alone.
package updatekey

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// Algorithm names how a key signs.
type Algorithm string

const (
	// Ed25519 signs with Ed25519 alone.
	Ed25519 Algorithm = "ed25519"
	// MLDSA65Ed25519 signs with ML-DSA-65 and Ed25519 both, each with the context hybridContext, so that neither signature passes for one of the other algorithm.
	MLDSA65Ed25519 Algorithm = "mldsa65-ed25519"
)

// hybridContext separates a hybrid key's signatures from those its halves would make alone.
const hybridContext = "nsgo-update " + string(MLDSA65Ed25519)

var (
	mldsa65         = mldsa.MLDSA65()
	hybridPublicLen = mldsa65.PublicKeySize() + ed25519.PublicKeySize
	hybridSigLen    = mldsa65.SignatureSize() + ed25519.SignatureSize
)

// PublicKey verifies an update's signatures.
type PublicKey struct {
	ed *[ed25519.PublicKeySize]byte
	ml *mldsa.PublicKey
}

// SecretKey signs an update.
type SecretKey struct {
	ed ed25519.PrivateKey
	ml *mldsa.PrivateKey
}

// Generate makes a key pair of the algorithm.
func Generate(alg Algorithm) (SecretKey, error) {
	_, ed, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return SecretKey{}, err
	}
	switch alg {
	case Ed25519:
		return SecretKey{ed: ed}, nil
	case MLDSA65Ed25519:
		ml, err := mldsa.GenerateKey(mldsa65)
		if err != nil {
			return SecretKey{}, err
		}
		return SecretKey{ed: ed, ml: ml}, nil
	}
	return SecretKey{}, fmt.Errorf("unknown key algorithm %q", alg)
}

// Algorithm is how the key signs.
func (k PublicKey) Algorithm() Algorithm {
	if k.ml != nil {
		return MLDSA65Ed25519
	}
	return Ed25519
}

// Ed25519 is the key itself, or a hybrid key's Ed25519 half, which Sparkle, WinSparkle and the legacy appcasts' readers verify installers with.
func (k PublicKey) Ed25519() ed25519.PublicKey {
	if k.ed == nil {
		return nil
	}
	return ed25519.PublicKey(k.ed[:])
}

func (k PublicKey) bytes() []byte {
	if k.ml != nil {
		return append(k.ml.Bytes(), k.ed[:]...)
	}
	return k.Ed25519()
}

// ID names a public key: the first 8 bytes of the SHA-256 of its bytes, in hex.
func (k PublicKey) ID() string {
	sum := sha256.Sum256(k.bytes())
	return hex.EncodeToString(sum[:8])
}

// String is the key's text form, which ParsePublic reads.
func (k PublicKey) String() string {
	text := base64.StdEncoding.EncodeToString(k.bytes())
	if k.ml != nil {
		return string(MLDSA65Ed25519) + ":" + text
	}
	return text
}

// Equal reports whether k and x are the same key.
func (k PublicKey) Equal(x PublicKey) bool {
	return k.ed != nil && x.ed != nil && k.String() == x.String()
}

// Verify reports whether sig is the key's signature of message.
func (k PublicKey) Verify(message, sig []byte) bool {
	if k.ed == nil {
		return false
	}
	if k.ml == nil {
		return len(sig) == ed25519.SignatureSize && ed25519.Verify(k.Ed25519(), message, sig)
	}
	if len(sig) != hybridSigLen {
		return false
	}
	split := mldsa65.SignatureSize()
	return mldsa.Verify(k.ml, message, sig[:split], &mldsa.Options{Context: hybridContext}) == nil &&
		ed25519.VerifyWithOptions(k.Ed25519(), message, sig[split:], &ed25519.Options{Context: hybridContext}) == nil
}

// Public is the secret key's public key.
func (k SecretKey) Public() PublicKey {
	if k.ed == nil {
		return PublicKey{}
	}
	pub := PublicKey{ed: (*[ed25519.PublicKeySize]byte)(k.ed.Public().(ed25519.PublicKey))}
	if k.ml != nil {
		pub.ml = k.ml.PublicKey()
	}
	return pub
}

// Ed25519 is the key itself, or a hybrid key's Ed25519 half, which signs the installers the legacy appcasts list.
func (k SecretKey) Ed25519() ed25519.PrivateKey { return k.ed }

// String is the key's text form, which ParseSecret reads.
func (k SecretKey) String() string {
	if k.ml != nil {
		return string(MLDSA65Ed25519) + ":" + base64.StdEncoding.EncodeToString(append(k.ml.Bytes(), k.ed.Seed()...))
	}
	return base64.StdEncoding.EncodeToString(k.ed.Seed())
}

// Sign signs message: with Ed25519, or a hybrid key's ML-DSA-65 signature followed by its Ed25519 one.
func (k SecretKey) Sign(message []byte) ([]byte, error) {
	if k.ed == nil {
		return nil, errors.New("no secret key")
	}
	if k.ml == nil {
		return ed25519.Sign(k.ed, message), nil
	}
	ml, err := k.ml.Sign(nil, message, &mldsa.Options{Context: hybridContext})
	if err != nil {
		return nil, err
	}
	ed, err := k.ed.Sign(nil, message, &ed25519.Options{Context: hybridContext})
	if err != nil {
		return nil, err
	}
	return append(ml, ed...), nil
}

// ParsePublic reads a public key String wrote, ignoring spaces around it.
func ParsePublic(text string) (PublicKey, error) {
	alg, b, err := decode(text, "a public key")
	if err != nil {
		return PublicKey{}, err
	}
	switch alg {
	case Ed25519:
		if len(b) != ed25519.PublicKeySize {
			return PublicKey{}, fmt.Errorf("a public key is %d bytes, not %d", len(b), ed25519.PublicKeySize)
		}
		return PublicKey{ed: (*[ed25519.PublicKeySize]byte)(b)}, nil
	default:
		if len(b) != hybridPublicLen {
			return PublicKey{}, fmt.Errorf("a %s public key is %d bytes, not %d", alg, len(b), hybridPublicLen)
		}
		split := mldsa65.PublicKeySize()
		ml, err := mldsa.NewPublicKey(mldsa65, b[:split])
		if err != nil {
			return PublicKey{}, fmt.Errorf("a %s public key: %v", alg, err)
		}
		return PublicKey{ed: (*[ed25519.PublicKeySize]byte)(b[split:]), ml: ml}, nil
	}
}

// ParseSecret reads a secret key String wrote, ignoring spaces around it.
func ParseSecret(text string) (SecretKey, error) {
	alg, b, err := decode(text, "a secret key")
	if err != nil {
		return SecretKey{}, err
	}
	switch alg {
	case Ed25519:
		if len(b) != ed25519.SeedSize {
			return SecretKey{}, fmt.Errorf("a secret key is %d bytes, not %d", len(b), ed25519.SeedSize)
		}
		return SecretKey{ed: ed25519.NewKeyFromSeed(b)}, nil
	default:
		if len(b) != mldsa.PrivateKeySize+ed25519.SeedSize {
			return SecretKey{}, fmt.Errorf("a %s secret key is %d bytes, not %d", alg, len(b), mldsa.PrivateKeySize+ed25519.SeedSize)
		}
		ml, err := mldsa.NewPrivateKey(mldsa65, b[:mldsa.PrivateKeySize])
		if err != nil {
			return SecretKey{}, fmt.Errorf("a %s secret key: %v", alg, err)
		}
		return SecretKey{ed: ed25519.NewKeyFromSeed(b[mldsa.PrivateKeySize:]), ml: ml}, nil
	}
}

func decode(text, what string) (Algorithm, []byte, error) {
	text = strings.TrimSpace(text)
	alg := Ed25519
	if rest, ok := strings.CutPrefix(text, string(MLDSA65Ed25519)+":"); ok {
		alg, text = MLDSA65Ed25519, rest
	} else if prefix, _, ok := strings.Cut(text, ":"); ok {
		return "", nil, fmt.Errorf("%s of unknown algorithm %q", what, prefix)
	}
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return "", nil, fmt.Errorf("%s is not base64: %v", what, err)
	}
	return alg, b, nil
}
