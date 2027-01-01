package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/authenticode"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/codesign"
)

// appleTimestampServer is Apple's own, the one the notary service accepts.
const appleTimestampServer = "http://timestamp.apple.com/ts01"

// runCodesign signs with Apple's codesign on a Mac and with package codesign elsewhere, which takes the arguments NSGo signs with.
func runCodesign(ctx context.Context, args ...string) error {
	if macHost || hasCustomRunner(ctx) {
		return run(ctx, "codesign", args...)
	}
	var o codesign.Options
	var file, identity string
	timestamp := false
	for i := 0; i < len(args); i++ {
		value := func() string {
			i++
			if i < len(args) {
				return args[i]
			}
			return ""
		}
		switch arg := args[i]; arg {
		case "--force", "--generate-entitlement-der": // what package codesign always does
		case "--sign":
			identity = value()
		case "--identifier":
			o.Identifier = value()
		case "--timestamp":
			timestamp = true
		case "--options":
			if v := value(); v != "runtime" {
				return fmt.Errorf("signing off a Mac knows no option %q", v)
			}
			o.Runtime = true
		case "--entitlements":
			data, err := os.ReadFile(value())
			if err != nil {
				return err
			}
			o.Entitlements = data
		default:
			if strings.HasPrefix(arg, "-") || file != "" {
				return fmt.Errorf("signing off a Mac knows no argument %q", arg)
			}
			file = arg
		}
	}
	if identity != "-" {
		key, err := appleSigningKey(identity)
		if err != nil {
			return err
		}
		o.Identity = key
		if timestamp {
			o.Stamp = &authenticode.Timestamp{URL: appleTimestampServer}
		}
	}
	return codesign.Sign(file, o)
}

// appleSigningKey is the certificate and key that identity names where there is no keychain: NSGO_APPLE_CERTIFICATE's.
func appleSigningKey(identity string) (*authenticode.Key, error) {
	return applePKCS12Key(identity, appleCertEnv, appleCertPasswordEnv)
}

// applePKCS12Key reads the .p12 the variable env names, whose certificate must be the one identity means, by its SHA-1 or by its name or a part of it, as codesign matches them.
func applePKCS12Key(identity, env, passwordEnv string) (*authenticode.Key, error) {
	source := os.Getenv(env)
	if source == "" {
		return nil, fmt.Errorf("signing with %q off a Mac needs its certificate: set %s to the .p12 and %s to its password", identity, env, passwordEnv)
	}
	key, err := loadApplePKCS12(source, os.Getenv(passwordEnv))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", env, err)
	}
	name := key.Cert.Subject.CommonName
	if identity == "" || !strings.EqualFold(identity, certSHA1Hex(key.Cert.Raw)) && !strings.Contains(name, identity) {
		return nil, fmt.Errorf("%s holds the certificate %q, not %q", env, name, identity)
	}
	return &authenticode.Key{Private: key.Private, Cert: key.Cert, Chain: codesign.Chain(key.Cert)}, nil
}

// installerCertificate is the SHA-1 of NSGO_APPLE_INSTALLER_CERTIFICATE's certificate, which must be an installer one of team.
func installerCertificate(team string) (string, error) {
	source := os.Getenv(appleInstallerCertEnv)
	if source == "" {
		return "", fmt.Errorf("the store's package needs team %s's Mac Installer Distribution certificate: set %s to the .p12 and %s to its password", team, appleInstallerCertEnv, appleInstallerCertPasswordEnv)
	}
	key, err := loadApplePKCS12(source, os.Getenv(appleInstallerCertPasswordEnv))
	if err != nil {
		return "", fmt.Errorf("%s: %w", appleInstallerCertEnv, err)
	}
	if name := key.Cert.Subject.CommonName; !strings.Contains(name, "Installer") || !strings.Contains(name, "("+team+")") {
		return "", fmt.Errorf("%s holds %q, not a Mac Installer Distribution certificate of team %s", appleInstallerCertEnv, name, team)
	}
	return certSHA1Hex(key.Cert.Raw), nil
}

// certificateIdentity picks the identity for a provisioning profile where there is no keychain: NSGO_APPLE_CERTIFICATE's SHA-1, which must be among the SHA-1s the profile allows.
func certificateIdentity(allowed []string) (string, error) {
	source := os.Getenv(appleCertEnv)
	if source == "" {
		return "", fmt.Errorf("signing with a provisioning profile off a Mac needs its certificate: set %s to the .p12 and %s to its password", appleCertEnv, appleCertPasswordEnv)
	}
	key, err := loadApplePKCS12(source, os.Getenv(appleCertPasswordEnv))
	if err != nil {
		return "", fmt.Errorf("%s: %w", appleCertEnv, err)
	}
	sha := certSHA1Hex(key.Cert.Raw)
	if !slices.Contains(allowed, sha) {
		return "", errors.New("the provisioning profile does not list the certificate in " + appleCertEnv)
	}
	return sha, nil
}
