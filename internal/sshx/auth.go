package sshx

import (
	"fmt"
	"net"
	"os"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"portkeeper/internal/model"
	"portkeeper/internal/secret"
)

func ClientConfig(srv model.Server, secrets secret.Store, hostKey ssh.HostKeyCallback, timeout time.Duration) (*ssh.ClientConfig, error) {
	methods, err := authMethods(srv.Auth, secrets)
	if err != nil {
		return nil, err
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	user := srv.User
	if user == "" {
		user = "root"
	}
	return &ssh.ClientConfig{
		User:            user,
		Auth:            methods,
		HostKeyCallback: hostKey,
		Timeout:         timeout,
		HostKeyAlgorithms: []string{
			ssh.KeyAlgoED25519,
			ssh.KeyAlgoECDSA256,
			ssh.KeyAlgoECDSA384,
			ssh.KeyAlgoECDSA521,
			ssh.KeyAlgoRSASHA256,
			ssh.KeyAlgoRSASHA512,
			ssh.KeyAlgoRSA,
		},
	}, nil
}

func authMethods(a model.Auth, secrets secret.Store) ([]ssh.AuthMethod, error) {
	switch a.Type {
	case model.AuthPassword, "":
		pw := a.Password
		if pw == "" && a.PasswordRef != "" && secrets != nil {
			v, err := secrets.Get(a.PasswordRef)
			if err != nil {
				return nil, fmt.Errorf("password: %w", err)
			}
			pw = v
		}
		if pw == "" {
			return nil, fmt.Errorf("empty password")
		}
		return []ssh.AuthMethod{ssh.Password(pw), ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
			ans := make([]string, len(questions))
			for i := range questions {
				ans[i] = pw
			}
			return ans, nil
		})}, nil
	case model.AuthKey:
		pem, err := loadKeyPEM(a, secrets)
		if err != nil {
			return nil, err
		}
		pass := a.Passphrase
		if pass == "" && a.PassphraseRef != "" && secrets != nil {
			pass, _ = secrets.Get(a.PassphraseRef)
		}
		signer, err := parseSigner(pem, pass)
		if err != nil {
			return nil, err
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	case model.AuthAgent:
		methods, err := agentAuth()
		if err != nil {
			return nil, err
		}
		return methods, nil
	default:
		return nil, fmt.Errorf("unknown auth type %s", a.Type)
	}
}

func loadKeyPEM(a model.Auth, secrets secret.Store) ([]byte, error) {
	if a.KeyMaterial != "" {
		return []byte(a.KeyMaterial), nil
	}
	if a.KeyMaterialRef != "" && secrets != nil {
		v, err := secrets.Get(a.KeyMaterialRef)
		if err != nil {
			return nil, err
		}
		return []byte(v), nil
	}
	if a.KeyPath != "" {
		return os.ReadFile(a.KeyPath)
	}
	return nil, fmt.Errorf("no private key provided")
}

func parseSigner(pem []byte, passphrase string) (ssh.Signer, error) {
	if passphrase == "" {
		s, err := ssh.ParsePrivateKey(pem)
		if err == nil {
			return s, nil
		}
		return nil, err
	}
	return ssh.ParsePrivateKeyWithPassphrase(pem, []byte(passphrase))
}

func agentAuth() ([]ssh.AuthMethod, error) {
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil, fmt.Errorf("SSH_AUTH_SOCK not set")
	}
	conn, err := net.Dial("unix", sock)
	if err != nil {
		return nil, fmt.Errorf("ssh-agent: %w", err)
	}
	ag := agent.NewClient(conn)
	return []ssh.AuthMethod{ssh.PublicKeysCallback(ag.Signers)}, nil
}

func Addr(host string, port int) string {
	if port <= 0 {
		port = 22
	}
	return net.JoinHostPort(host, fmt.Sprintf("%d", port))
}
