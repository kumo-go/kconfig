package identity

import (
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// UriType identifies the type of a URI.
type UriType int

const (
	LocalFileType UriType = iota
	EtcdType
	RedisType
	HTTPType
	HTTPSType
)

// Uri represents a parsed resource URI.
type Uri struct {
	Type     UriType
	Scheme   string
	Userinfo *url.Userinfo
	Host     string
	Port     int
	Path     string
	RawQuery string
	Fragment string
	KeyPath  string
}

// Parse parses a URI or local filesystem path and normalizes its key path.
func Parse(raw string) (*Uri, error) {
	u, err := parseURI(raw)
	if err != nil {
		return nil, err
	}
	if err := u.Normalize(); err != nil {
		return nil, err
	}
	return u, nil
}

// parseURI parses URI fields without deriving the backend key path.
func parseURI(raw string) (*Uri, error) {
	if raw == "" {
		return nil, fmt.Errorf("URI cannot be empty")
	}

	// Windows drive paths must not be interpreted as URI schemes.
	if isWindowsDrivePath(raw) {
		return newLocalFile(raw), nil
	}

	// UNC paths.
	if isUNCPath(raw) {
		return newLocalFile(raw), nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse URI %q: %w", raw, err)
	}

	if u.Scheme == "" {
		return newLocalFile(raw), nil
	}

	switch strings.ToLower(u.Scheme) {
	case "file":
		return fromURL(u, LocalFileType)

	case "etcd":
		if u.Host == "" {
			return nil, fmt.Errorf("invalid etcd URI %q: host is required", raw)
		}
		return fromURL(u, EtcdType)

	case "redis":
		if u.Host == "" {
			return nil, fmt.Errorf("invalid redis URI %q: host is required", raw)
		}
		return fromURL(u, RedisType)

	case "http":
		if u.Host == "" {
			return nil, fmt.Errorf("invalid HTTP URI %q: host is required", raw)
		}
		return fromURL(u, HTTPType)

	case "https":
		if u.Host == "" {
			return nil, fmt.Errorf("invalid HTTPS URI %q: host is required", raw)
		}
		return fromURL(u, HTTPSType)

	default:
		return nil, fmt.Errorf("unsupported URI scheme %q", u.Scheme)
	}
}

func fromURL(u *url.URL, uriType UriType) (*Uri, error) {
	host := u.Hostname()

	var port int
	if rawPort := u.Port(); rawPort != "" {
		parsedPort, err := strconv.Atoi(rawPort)
		if err != nil {
			return nil, fmt.Errorf("invalid URI port %q: %w", rawPort, err)
		}
		if parsedPort < 1 || parsedPort > 65535 {
			return nil, fmt.Errorf("URI port out of range: %d", parsedPort)
		}
		port = parsedPort
	}

	return &Uri{
		Type:     uriType,
		Scheme:   strings.ToLower(u.Scheme),
		Userinfo: u.User,
		Host:     host,
		Port:     port,
		Path:     u.Path,
		RawQuery: u.RawQuery,
		Fragment: u.Fragment,
	}, nil
}

func newLocalFile(path string) *Uri {
	return &Uri{
		Type:   LocalFileType,
		Scheme: "file",
		Path:   path,
	}
}

func isWindowsDrivePath(path string) bool {
	return runtime.GOOS == "windows" &&
		len(path) >= 2 &&
		((path[0] >= 'a' && path[0] <= 'z') ||
			(path[0] >= 'A' && path[0] <= 'Z')) &&
		path[1] == ':'
}

func isUNCPath(path string) bool {
	return strings.HasPrefix(path, `\\`) ||
		strings.HasPrefix(path, `//`)
}

// URL converts Uri into url.URL.
func (u *Uri) URL() *url.URL {
	if u == nil {
		return nil
	}

	host := u.Host
	if host != "" {
		switch {
		case u.Port > 0:
			host = net.JoinHostPort(host, strconv.Itoa(u.Port))

		case strings.Contains(host, ":"):
			// IPv6 address without an explicit port.
			host = "[" + host + "]"
		}
	}

	return &url.URL{
		Scheme:   u.Scheme,
		User:     u.Userinfo,
		Host:     host,
		Path:     u.Path,
		RawQuery: u.RawQuery,
		Fragment: u.Fragment,
	}
}

// String returns the URI string representation.
func (u *Uri) String() string {
	parsed := u.URL()
	if parsed == nil {
		return ""
	}
	return parsed.String()
}

// LocalPath returns the local filesystem path.
func (u *Uri) LocalPath() string {
	if u == nil || u.Type != LocalFileType {
		return ""
	}
	return u.KeyPath
}

// IsLocalFile reports whether this is a local filesystem URI.
func (u *Uri) IsLocalFile() bool {
	return u != nil && u.Type == LocalFileType
}

// IsEtcd reports whether this is an etcd URI.
func (u *Uri) IsEtcd() bool {
	return u != nil && u.Type == EtcdType
}

// IsRedis reports whether this is a Redis URI.
func (u *Uri) IsRedis() bool {
	return u != nil && u.Type == RedisType
}

// IsHTTP reports whether this is an HTTP URI.
func (u *Uri) IsHTTP() bool {
	return u != nil && u.Type == HTTPType
}

// IsHTTPS reports whether this is an HTTPS URI.
func (u *Uri) IsHTTPS() bool {
	return u != nil && u.Type == HTTPSType
}

// Username returns the URI username.
func (u *Uri) Username() string {
	if u == nil || u.Userinfo == nil {
		return ""
	}
	return u.Userinfo.Username()
}

// Password returns the URI password.
func (u *Uri) Password() (string, bool) {
	if u == nil || u.Userinfo == nil {
		return "", false
	}
	return u.Userinfo.Password()
}

// SetUserinfo sets URI user information.
func (u *Uri) SetUserinfo(userinfo *url.Userinfo) {
	if u == nil {
		return
	}
	u.Userinfo = userinfo
}

// SetUser sets URI username and password.
func (u *Uri) SetUser(username, password string) {
	if u == nil {
		return
	}
	u.Userinfo = url.UserPassword(username, password)
}

// Normalize normalizes the URI resource path into KeyPath.
func (u *Uri) Normalize() error {
	if u == nil {
		return fmt.Errorf("URI cannot be nil")
	}

	var keyPath string

	switch u.Type {
	case LocalFileType:
		path := u.Path

		if u.Host != "" {
			if runtime.GOOS == "windows" {
				path = `\\` + u.Host + `\` +
					strings.TrimLeft(filepath.FromSlash(path), `\/`)
			} else {
				path = "//" + u.Host + "/" +
					strings.TrimLeft(filepath.ToSlash(path), "/")
			}
		} else {
			if runtime.GOOS == "windows" &&
				len(path) >= 3 &&
				path[0] == '/' &&
				path[2] == ':' {
				path = path[1:]
			}
			path = filepath.FromSlash(path)
		}

		if path == "" {
			return fmt.Errorf("local file path cannot be empty")
		}

		abs, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("normalize local file path %q: %w", path, err)
		}
		keyPath = filepath.Clean(abs)

	case EtcdType:
		if u.Path == "" {
			return fmt.Errorf("etcd key cannot be empty")
		}
		keyPath = strings.TrimPrefix(u.Path, "/")

	case RedisType:
		if u.Path == "" {
			return fmt.Errorf("Redis key cannot be empty")
		}
		keyPath = u.Path

	case HTTPType, HTTPSType:
		keyPath = u.Path
		if keyPath == "" {
			keyPath = "/"
		}

	default:
		return fmt.Errorf("unsupported URI type: %d", u.Type)
	}

	if (u.Type == EtcdType || u.Type == RedisType) && keyPath == "" {
		return fmt.Errorf("URI key cannot be empty")
	}

	u.KeyPath = keyPath
	return nil
}
