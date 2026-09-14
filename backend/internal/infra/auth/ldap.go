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

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/go-ldap/ldap/v3"

	"github.com/amyasnikov/iacinator/internal/domain/settings"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
)

const ldapTimeout = 10 * time.Second

type LDAPProvider struct {
	settings   settings.LDAPSettings
	groupRegex *regexp.Regexp
}

func NewLDAPProvider(value settings.LDAPSettings) *LDAPProvider {
	re := value.Teams.MatchRegex
	if re == "" {
		re = ".*"
	}
	groupRegex := regexp.MustCompile(re)
	return &LDAPProvider{
		settings:   value,
		groupRegex: groupRegex,
	}
}

func (p *LDAPProvider) GetName() string {
	return string(user.IdentitySourceLDAP)
}

func (p *LDAPProvider) AuthenticatePassword(
	ctx context.Context, username, password string,
) (portsauth.Identity, error) {
	if !p.settings.Enabled {
		return portsauth.Identity{}, portsauth.ErrUserNotFound
	}
	conn, err := p.dial()
	if err != nil {
		return portsauth.Identity{}, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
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
		if err, ok := errors.AsType[*ldap.Error](err); ok && err.ResultCode == ldap.LDAPResultInvalidCredentials {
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
	filter, err := p.settings.User.RenderFilter(username)
	if err != nil {
		return nil, err
	}
	result, err := conn.Search(
		ldap.NewSearchRequest(
			p.settings.User.BaseDN,
			ldap.ScopeWholeSubtree,
			ldap.NeverDerefAliases,
			2,
			0,
			false,
			filter,
			[]string{p.settings.User.UsernameAttribute, p.settings.User.EmailAttribute},
			nil,
		),
	)
	if ldap.IsErrorWithCode(err, ldap.LDAPResultNoSuchObject) {
		return nil, portsauth.ErrUserNotFound
	}
	if len(result.Entries) != 1 {
		return nil, portsauth.ErrUserNotFound
	}
	return result.Entries[0], nil
}

func (p *LDAPProvider) findGroups(
	ctx context.Context, conn *ldap.Conn, memberDN, username string,
) ([]portsauth.ExternalGroup, error) {
	queue := []string{memberDN}
	seen := mapset.NewSet[string]()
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
			if !seen.Add(dn.String()) {
				continue
			}
			group := portsauth.ExternalGroup{
				ID:   entry.DN,
				Name: entry.GetAttributeValue(p.settings.Teams.NameAttribute),
			}
			if p.groupMatches(group) {
				groups = append(groups, group)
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

func (p *LDAPProvider) groupMatches(group portsauth.ExternalGroup) bool {
	switch p.settings.Teams.RegexAppliesTo {
	case settings.TeamRegexAppliesToExternalID:
		return p.groupRegex.MatchString(group.ID)
	case settings.TeamRegexAppliesToFullName:
		return p.groupRegex.MatchString(group.Name)
	default:
		panic(fmt.Sprintf("invalid settings.teams.regex_applies_to: %s", p.settings.Teams.RegexAppliesTo))
	}
}

func (p *LDAPProvider) searchGroups(conn *ldap.Conn, memberDN, username string) ([]*ldap.Entry, error) {
	filter, err := p.settings.Teams.RenderFilter(username, memberDN)
	if err != nil {
		return nil, err
	}
	result, err := conn.Search(
		ldap.NewSearchRequest(
			p.settings.Teams.BaseDN,
			ldap.ScopeWholeSubtree,
			ldap.NeverDerefAliases,
			0,
			0,
			false,
			filter,
			[]string{p.settings.Teams.NameAttribute},
			nil,
		),
	)
	if err != nil {
		return nil, err
	}
	return result.Entries, nil
}
