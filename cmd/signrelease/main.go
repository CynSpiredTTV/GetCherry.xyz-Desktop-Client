// signrelease signs a release for the app's updater. The release build carries the public half in
// update.Signer; this tool holds the private half.
//
//	go run ./cmd/signrelease -key release.key -zip CherryDesktop-windows-amd64.zip
//
// It writes <zip>.sha256 and <zip>.sig next to the zip, which are published with the release.
// Keep the key file out of the repository: .gitignore already refuses *.key.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
)

func main() {
	keyPath := flag.String("key", "release.key", "the private key file")
	zipPath := flag.String("zip", "", "the release zip to sign")
	gen := flag.Bool("gen", false, "make a new key pair and print the public half")
	flag.Parse()

	if *gen {
		pub, priv, err := ed25519.GenerateKey(nil)
		if err != nil {
			die(err)
		}
		if err := os.WriteFile(*keyPath, []byte(base64.StdEncoding.EncodeToString(priv)), 0o600); err != nil {
			die(err)
		}
		fmt.Println("private key written to", *keyPath, "(keep it secret)")
		fmt.Println("update.Signer value:")
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}

	if *zipPath == "" {
		die(fmt.Errorf("give -zip, or -gen to make a key"))
	}
	raw, err := os.ReadFile(*keyPath)
	if err != nil {
		die(err)
	}
	priv, err := base64.StdEncoding.DecodeString(string(raw))
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		die(fmt.Errorf("%s is not a private key made by -gen", *keyPath))
	}

	zipBytes, err := os.ReadFile(*zipPath)
	if err != nil {
		die(err)
	}
	sum := sha256.Sum256(zipBytes)
	digest := sum[:]
	sig := ed25519.Sign(ed25519.PrivateKey(priv), digest)

	if err := os.WriteFile(*zipPath+".sha256", []byte(hex.EncodeToString(digest)+"\n"), 0o644); err != nil {
		die(err)
	}
	if err := os.WriteFile(*zipPath+".sig", []byte(base64.StdEncoding.EncodeToString(sig)+"\n"), 0o644); err != nil {
		die(err)
	}
	fmt.Println("signed", *zipPath)
	fmt.Println("  sha256", hex.EncodeToString(digest))
}

func die(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
