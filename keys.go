package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func ensureKeys(dir string) error {
	privatePath := filepath.Join(dir, "priv.key")
	publicPath := filepath.Join(dir, "pub.key")

	privateKey, err := os.ReadFile(privatePath)
	if os.IsNotExist(err) {
		if _, err := os.Lstat(publicPath); os.IsNotExist(err) {
			_, key, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				return err
			}
			if err := writeKey(privatePath, key, 0600); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		privateKey, err = os.ReadFile(privatePath)
	}
	if err != nil {
		return err
	}
	if len(privateKey) != ed25519.PrivateKeySize {
		return fmt.Errorf("invalid Ed25519 private key in %q", privatePath)
	}

	publicKey := ed25519.PrivateKey(privateKey).Public().(ed25519.PublicKey)
	storedKey, err := os.ReadFile(publicPath)
	if os.IsNotExist(err) {
		if err := writeKey(publicPath, publicKey, 0644); err != nil {
			return err
		}
		storedKey, err = os.ReadFile(publicPath)
	}
	if err != nil {
		return err
	}
	if !bytes.Equal(storedKey, publicKey) {
		return fmt.Errorf("public key in %q does not match %q", publicPath, privatePath)
	}
	return nil
}

func writeKey(path string, key []byte, mode os.FileMode) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".key-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(key)
	modeErr := file.Chmod(mode)
	closeErr := file.Close()
	if err := errors.Join(writeErr, modeErr, closeErr); err != nil {
		return err
	}
	if err := os.Link(file.Name(), path); err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}
