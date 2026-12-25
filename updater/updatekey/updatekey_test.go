package updatekey

import (
	"bytes"
	"crypto/ed25519"
	"strings"
	"testing"
)

// Keys nsgo keygen printed before update keys had a package of their own read the same: this pair's secret key is the seed 0, 1, …, 31.
func TestReadsKeysKeygenPrinted(t *testing.T) {
	const secret, public = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=", "A6EHv/POEL4dcN0Y50vAmWfk1jCbpQ1fHdyGZBJVMbg="
	key, err := ParseSecret(" " + secret + "\n")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := ParsePublic(public)
	if err != nil {
		t.Fatal(err)
	}
	if !key.Public().Equal(pub) || pub.Algorithm() != Ed25519 {
		t.Fatal("the secret key is not the public key's")
	}
	if key.String() != secret || pub.String() != public || pub.ID() != "56475aa75463474c" {
		t.Fatalf("wrote %s, %s, %s", key, pub, pub.ID())
	}
	// Sparkle's and the appcasts' signatures are plain Ed25519 over the installer.
	sig, err := key.Sign([]byte("installer"))
	if err != nil || !ed25519.Verify(pub.Ed25519(), []byte("installer"), sig) {
		t.Fatalf("Ed25519 signature does not verify as plain Ed25519: %v", err)
	}
}

func TestRoundTrips(t *testing.T) {
	for _, alg := range []Algorithm{Ed25519, MLDSA65Ed25519} {
		key, err := Generate(alg)
		if err != nil {
			t.Fatal(err)
		}
		back, err := ParseSecret(key.String())
		if err != nil || back.String() != key.String() {
			t.Fatalf("%s: the secret key came back as %s, %v", alg, back, err)
		}
		pub := key.Public()
		if pub.Algorithm() != alg || back.Public().ID() != pub.ID() {
			t.Fatalf("%s: public key %s from the parsed secret key", alg, back.Public().Algorithm())
		}
		if back, err := ParsePublic(pub.String()); err != nil || !back.Equal(pub) {
			t.Fatalf("%s: the public key came back as %s, %v", alg, back, err)
		}
		if alg == MLDSA65Ed25519 && !strings.HasPrefix(pub.String(), "mldsa65-ed25519:") {
			t.Fatalf("hybrid public key %.40s…", pub)
		}
	}
}

func TestSignsAndVerifies(t *testing.T) {
	for _, alg := range []Algorithm{Ed25519, MLDSA65Ed25519} {
		key, _ := Generate(alg)
		other, _ := Generate(alg)
		msg := []byte("nsgo-update.yaml")
		sig, err := key.Sign(msg)
		if err != nil {
			t.Fatal(err)
		}
		if !key.Public().Verify(msg, sig) {
			t.Fatalf("%s: signature does not verify", alg)
		}
		if key.Public().Verify([]byte("nsgo-update.yamL"), sig) {
			t.Errorf("%s: tampered message verifies", alg)
		}
		if other.Public().Verify(msg, sig) {
			t.Errorf("%s: another key verifies", alg)
		}
		for _, i := range []int{0, len(sig) / 2, len(sig) - 1} {
			bad := bytes.Clone(sig)
			bad[i] ^= 1
			if key.Public().Verify(msg, bad) {
				t.Errorf("%s: signature with byte %d flipped verifies", alg, i)
			}
		}
		if key.Public().Verify(msg, sig[:len(sig)-1]) || key.Public().Verify(msg, nil) {
			t.Errorf("%s: short signature verifies", alg)
		}
	}
}

// A hybrid signature needs both halves, and its Ed25519 half signs with a context of its own, so it passes for no plain Ed25519 signature of its key.
func TestHybridNeedsBothHalves(t *testing.T) {
	key, _ := Generate(MLDSA65Ed25519)
	msg := []byte("manifest")
	sig, _ := key.Sign(msg)
	split := len(sig) - ed25519.SignatureSize
	if ed25519.Verify(key.Public().Ed25519(), msg, sig[split:]) {
		t.Error("the hybrid's Ed25519 half verifies as plain Ed25519")
	}
	other, _ := Generate(MLDSA65Ed25519)
	otherSig, _ := other.Sign(msg)
	mixed := append(bytes.Clone(otherSig[:split]), sig[split:]...)
	if key.Public().Verify(msg, mixed) {
		t.Error("a hybrid signature with another key's ML-DSA half verifies")
	}
	mixed = append(bytes.Clone(sig[:split]), otherSig[split:]...)
	if key.Public().Verify(msg, mixed) {
		t.Error("a hybrid signature with another key's Ed25519 half verifies")
	}
}

func TestRefusesWhatIsNoKey(t *testing.T) {
	for _, text := range []string{"", "not base64!", "AAEC", "mldsa65-ed25519:AAEC", "rsa:AAEC", "mldsa65-ed25519:" + strings.Repeat("A", 44)} {
		if _, err := ParsePublic(text); err == nil || !strings.Contains(err.Error(), "public key") {
			t.Errorf("ParsePublic(%q): %v", text, err)
		}
		if _, err := ParseSecret(text); err == nil || !strings.Contains(err.Error(), "secret key") {
			t.Errorf("ParseSecret(%q): %v", text, err)
		}
	}
	if _, err := Generate("rsa"); err == nil {
		t.Error("Generate made an rsa key")
	}
	var zero PublicKey
	if zero.Verify(nil, nil) {
		t.Error("the zero key verifies")
	}
}
