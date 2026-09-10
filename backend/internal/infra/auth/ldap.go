package auth

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"

	"github.com/amyasnikov/iacinator/internal/domain/settings"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
)

const ldapTimeout = 10 * time.Second

type LDAPProvider struct{ settings settings.LDAPSettings }

func NewLDAPProvider(value settings.LDAPSettings) *LDAPProvider {
	return &LDAPProvider{settings: value}
}
func (p *LDAPProvider) GetName() string { return string(user.IdentitySourceLDAP) }

func (p *LDAPProvider) AuthenticatePassword(
	ctx context.Context, username, password string,
) (portsauth.Identity, error) {
	if !p.settings.Enabled {
		return portsauth.Identity{}, portsauth.ErrUserNotFound
	}
	if password == "" {
		return portsauth.Identity{}, portsauth.ErrAuthRejected
	}
	conn, err := p.dial()
	if err != nil {
		return portsauth.Identity{}, err
	}
	defer conn.Close()
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-done:
		}
	}()
	defer close(done)
	if err = conn.Bind(p.settings.BindDN, p.settings.BindPassword); err != nil {
		return portsauth.Identity{}, fmt.Errorf("LDAP service bind: %w", err)
	}
	entry, err := p.findUser(conn, username)
	if err != nil {
		return portsauth.Identity{}, err
	}
	canonical := entry.GetAttributeValue(p.settings.User.UsernameAttribute)
	email := entry.GetAttributeValue(p.settings.User.EmailAttribute)
	if canonical == "" || email == "" {
		return portsauth.Identity{}, portsauth.ErrUserNotFound
	}
	if err = conn.Bind(entry.DN, password); err != nil {
		var ldapErr *ldap.Error
		if errors.As(err, &ldapErr) && ldapErr.ResultCode == ldap.LDAPResultInvalidCredentials {
			return portsauth.Identity{}, portsauth.ErrAuthRejected
		}
		return portsauth.Identity{}, err
	}
	if err = conn.Bind(p.settings.BindDN, p.settings.BindPassword); err != nil {
		return portsauth.Identity{}, fmt.Errorf("LDAP service rebind: %w", err)
	}
	groups, err := p.findGroups(ctx, conn, entry.DN, canonical)
	if err != nil {
		return portsauth.Identity{}, err
	}
	return portsauth.Identity{Source: user.IdentitySourceLDAP, Username: canonical, Email: email, Groups: groups}, nil
}

func (p *LDAPProvider) dial() (*ldap.Conn, error) {
	dialer := &net.Dialer{Timeout: ldapTimeout}
	opts := []ldap.DialOpt{ldap.DialWithDialer(dialer)}
	if strings.HasPrefix(p.settings.URL, "ldaps://") {
		roots, err := x509.SystemCertPool()
		if err != nil {
			return nil, err
		}
		if p.settings.CACertificate != "" && !roots.AppendCertsFromPEM([]byte(p.settings.CACertificate)) {
			return nil, errors.New("invalid LDAP CA certificate")
		}
		opts = append(opts, ldap.DialWithTLSConfig(&tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}))
	}
	conn, err := ldap.DialURL(p.settings.URL, opts...)
	if err == nil {
		conn.SetTimeout(ldapTimeout)
	}
	return conn, err
}

func (p *LDAPProvider) findUser(conn *ldap.Conn, username string) (*ldap.Entry, error) {
	filter := strings.ReplaceAll(p.settings.User.Filter, "{{username}}", ldap.EscapeFilter(username))
	result, err := conn.Search(ldap.NewSearchRequest(p.settings.User.BaseDN, ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases, 2, 0, false, filter,
		[]string{p.settings.User.UsernameAttribute, p.settings.User.EmailAttribute}, nil))
	if err != nil {
		return nil, err
	}
	if len(result.Entries) != 1 {
		return nil, portsauth.ErrUserNotFound
	}
	return result.Entries[0], nil
}

func (p *LDAPProvider) findGroups(
	ctx context.Context, conn *ldap.Conn, memberDN, username string,
) ([]portsauth.ExternalGroup, error) {
	match, err := regexp.Compile(p.settings.Teams.MatchRegex)
	if err != nil {
		return nil, err
	}
	queue := []string{memberDN}
	seen := []*ldap.DN{}
	groups := []portsauth.ExternalGroup{}
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		current := queue[0]
		queue = queue[1:]
		entries, err := p.searchGroups(conn, current, username)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			dn, err := ldap.ParseDN(entry.DN)
			if err != nil {
				return nil, err
			}
			duplicate := false
			for _, existing := range seen {
				if existing.Equal(dn) {
					duplicate = true
					break
				}
			}
			if duplicate {
				continue
			}
			seen = append(seen, dn)
			name := entry.GetAttributeValue(p.settings.Teams.NameAttribute)
			if p.settings.Teams.MatchRegex == "" || match.MatchString(name) {
				groups = append(groups, portsauth.ExternalGroup{ID: entry.DN, Name: name})
			}
			if p.settings.Teams.Recursive {
				queue = append(queue, entry.DN)
			}
		}
		if !p.settings.Teams.Recursive {
			break
		}
	}
	return groups, nil
}

func (p *LDAPProvider) searchGroups(conn *ldap.Conn, memberDN, username string) ([]*ldap.Entry, error) {
	filter := strings.ReplaceAll(p.settings.Teams.Filter, "{{member_dn}}", ldap.EscapeFilter(memberDN))
	filter = strings.ReplaceAll(filter, "{{username}}", ldap.EscapeFilter(username))
	result, err := conn.Search(ldap.NewSearchRequest(p.settings.Teams.BaseDN, ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases, 0, 0, false, filter, []string{p.settings.Teams.NameAttribute}, nil))
	if err != nil {
		return nil, err
	}
	return result.Entries, nil
}
