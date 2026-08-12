package sshclient

import (
	"context"
	"fmt"
	"net"
	"os"

	"github.com/example/ssh-script-manager/internal/config"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type Client interface {
	Upload(ctx context.Context, remotePath string, data []byte, mode os.FileMode) error
	Run(ctx context.Context, command string) (string, error)
	Close() error
}

type Factory struct {
	cfg config.SSHConfig
}

func NewFactory(cfg config.SSHConfig) *Factory {
	return &Factory{cfg: cfg}
}

func (f *Factory) Connect(host, user, password string) (Client, error) {
	var hostKeyCallback ssh.HostKeyCallback
	if f.cfg.StrictHostKeyCheck && f.cfg.KnownHosts != "" {
		cb, err := knownhosts.New(f.cfg.KnownHosts)
		if err != nil {
			return nil, fmt.Errorf("known_hosts: %w", err)
		}
		hostKeyCallback = cb
	} else {
		hostKeyCallback = ssh.InsecureIgnoreHostKey()
	}

	cfg := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: hostKeyCallback,
		Timeout:         f.cfg.Timeout,
	}

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, "22"), f.cfg.Timeout)
	if err != nil {
		return nil, fmt.Errorf("dial SSH: %w", err)
	}

	cc, chans, reqs, err := ssh.NewClientConn(conn, net.JoinHostPort(host, "22"), cfg)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("SSH handshake: %w", err)
	}

	return &client{
		ssh:    ssh.NewClient(cc, chans, reqs),
		config: cfg,
	}, nil
}

type client struct {
	ssh    *ssh.Client
	config *ssh.ClientConfig
}

func (c *client) Run(ctx context.Context, command string) (string, error) {
	session, err := c.ssh.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	type result struct {
		out []byte
		err error
	}
	ch := make(chan result, 1)

	go func() {
		out, err := session.CombinedOutput(command)
		ch <- result{out: out, err: err}
	}()

	select {
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGTERM)
		return "", ctx.Err()
	case res := <-ch:
		if res.err != nil {
			return string(res.out), fmt.Errorf("remote command: %w; output=%s", res.err, string(res.out))
		}
		return string(res.out), nil
	}
}

func (c *client) Upload(ctx context.Context, remotePath string, data []byte, mode os.FileMode) error {
	type result struct{ err error }
	ch := make(chan result, 1)

	go func() {
		s, err := sftp.NewClient(c.ssh)
		if err != nil {
			ch <- result{err}
			return
		}
		defer s.Close()

		f, err := s.OpenFile(remotePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC)
		if err != nil {
			ch <- result{err}
			return
		}
		defer f.Close()

		if _, err := f.Write(data); err != nil {
			ch <- result{err}
			return
		}
		if err := f.Chmod(mode); err != nil {
			ch <- result{err}
			return
		}
		ch <- result{}
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case res := <-ch:
		return res.err
	}
}

func (c *client) Close() error {
	return c.ssh.Close()
}

