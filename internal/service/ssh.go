package service

import (
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"
)

type SSHClient struct {
	config *ssh.ClientConfig
	host   string
}

type SSHService interface {
	Connect() (*ssh.Client, error)
	ExecuteCommand(client *ssh.Client, command string) ([]byte, error)
}

func NewSSHClient(keyPath, user, host, port string) (*SSHClient, error) {

	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read SSH key: %w", err)
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SSH key: %w", err)
	}

	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	return &SSHClient{
		config: config,
		host:   fmt.Sprintf("%s:%s", host, port),
	}, nil
}

func (s *SSHClient) Connect() (*ssh.Client, error) {

	client, err := ssh.Dial("tcp", s.host, s.config)
	if err != nil {
		return nil, fmt.Errorf("failed to dial SSH: %w", err)
	}
	return client, nil
}

func (s *SSHClient) ExecuteCommand(client *ssh.Client, command string) ([]byte, error) {
	session, err := client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		// Don't return error for command execution failures, just log them
		// This allows us to handle cases where the command runs but returns non-zero exit code
	}

	return output, nil
}
