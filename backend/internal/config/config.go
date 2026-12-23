package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	ListenHost           string
	ListenPort           string
	PhotoCount           int
	ImmichAPI            string
	APIKey               string
	FrontendDir          string
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	DBSSLMode            string
	FaceMaxDistance      float64
	FaceMaxResults       int
	DoorbellHost         string
	DoorbellPort         string
	DoorbellAPIKey       string
	MLURL                string
	PersonPhotos         int
	PublicBaseURL        string
	SynologyURL          string
	SynologyUser         string
	SynologyPassword     string
	SynologyMount        string
	SynologyShare        string
	SynologyLibraryMount string
	SynologyLibraryShare string
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.ListenHost, c.ListenPort)
}

func (c Config) DatabaseURL() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DBUser, c.DBPassword),
		Host:     net.JoinHostPort(c.DBHost, c.DBPort),
		Path:     "/" + c.DBName,
		RawQuery: "sslmode=" + url.QueryEscape(c.DBSSLMode),
	}
	return u.String()
}

func LoadDotEnv() {
	loadDotEnv(".env")
	loadDotEnv(filepath.Join("backend", ".env"))
}

func FromEnv() (Config, error) {
	port := env("GO_LISTEN_PORT", "8080")
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("GO_LISTEN_PORT must be a port number")
	}

	count, err := strconv.Atoi(env("IN_MEM_PIC_AMT", "40"))
	if err != nil || count < 1 || count > 1000 {
		return Config{}, fmt.Errorf("IN_MEM_PIC_AMT must be an integer from 1 to 1000")
	}

	rawURL := strings.TrimSpace(os.Getenv("IMMICH_URL"))
	if rawURL == "" {
		return Config{}, fmt.Errorf("IMMICH_URL is required")
	}
	apiURL, err := NormalizeImmichAPI(rawURL)
	if err != nil {
		return Config{}, err
	}

	apiKey := strings.TrimSpace(os.Getenv("IMMICH_RO_API_KEY"))
	if apiKey == "" {
		return Config{}, fmt.Errorf("IMMICH_RO_API_KEY is required")
	}

	distance, err := strconv.ParseFloat(env("IMMICH_FACE_MAX_DISTANCE", "0.5"), 64)
	if err != nil || distance <= 0 || distance > 2 {
		return Config{}, fmt.Errorf("IMMICH_FACE_MAX_DISTANCE must be greater than 0 and at most 2")
	}
	results, err := strconv.Atoi(env("IMMICH_FACE_MAX_RESULTS", "5"))
	if err != nil || results < 1 || results > 50 {
		return Config{}, fmt.Errorf("IMMICH_FACE_MAX_RESULTS must be an integer from 1 to 50")
	}
	personPhotos, err := strconv.Atoi(env("DOORBELL_PERSON_PHOTOS", "4"))
	if err != nil || personPhotos < 1 || personPhotos > 40 {
		return Config{}, fmt.Errorf("DOORBELL_PERSON_PHOTOS must be an integer from 1 to 40")
	}
	sslMode := env("IMMICH_DB_SSLMODE", "disable")
	switch sslMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		return Config{}, fmt.Errorf("IMMICH_DB_SSLMODE must be disable, require, verify-ca, or verify-full")
	}

	frontend := strings.TrimSpace(os.Getenv("FRONTEND_DIR"))
	if frontend == "" {
		frontend = findFrontend()
	} else if abs, err := filepath.Abs(frontend); err == nil {
		frontend = abs
	}

	return Config{
		ListenHost:           env("GO_LISTEN_HOST", "127.0.0.1"),
		ListenPort:           port,
		PhotoCount:           count,
		ImmichAPI:            apiURL,
		APIKey:               apiKey,
		FrontendDir:          frontend,
		DBHost:               env("IMMICH_DB_HOST", "127.0.0.1"),
		DBPort:               env("IMMICH_DB_PORT", "5432"),
		DBUser:               env("IMMICH_DB_USER", "postgres"),
		DBPassword:           os.Getenv("IMMICH_DB_PASSWORD"),
		DBName:               env("IMMICH_DB_NAME", "immich"),
		DBSSLMode:            sslMode,
		FaceMaxDistance:      distance,
		FaceMaxResults:       results,
		DoorbellHost:         env("UNIFI_DOORBELL_HOST", ""),
		DoorbellPort:         env("UNIFI_DOORBELL_PORT", "443"),
		DoorbellAPIKey:       strings.TrimSpace(os.Getenv("UNIFI_API_KEY")),
		MLURL:                mlURL(apiURL),
		PersonPhotos:         personPhotos,
		PublicBaseURL:        publicBase(env("GO_LISTEN_HOST", "127.0.0.1"), port),
		SynologyURL:          strings.TrimRight(strings.TrimSpace(os.Getenv("SYNOLOGY_URL")), "/"),
		SynologyUser:         strings.TrimSpace(os.Getenv("SYNOLOGY_USERNAME")),
		SynologyPassword:     os.Getenv("SYNOLOGY_PASSWORD"),
		SynologyMount:        strings.TrimSpace(os.Getenv("SYNOLOGY_MOUNT")),
		SynologyShare:        strings.TrimSpace(os.Getenv("SYNOLOGY_SHARE")),
		SynologyLibraryMount: strings.TrimSpace(os.Getenv("SYNOLOGY_LIBRARY_MOUNT")),
		SynologyLibraryShare: strings.TrimSpace(os.Getenv("SYNOLOGY_LIBRARY_SHARE")),
	}, nil
}

func (c Config) SynologyEnabled() bool {
	return c.SynologyURL != "" && c.SynologyUser != "" && c.SynologyPassword != "" && c.SynologyMount != "" && c.SynologyShare != ""
}

func mlURL(apiURL string) string {
	if raw := strings.TrimSpace(os.Getenv("IMMICH_ML_URL")); raw != "" {
		return strings.TrimRight(raw, "/")
	}
	u, err := url.Parse(apiURL)
	if err != nil || u.Hostname() == "" {
		return "http://127.0.0.1:3003"
	}
	return "http://" + net.JoinHostPort(u.Hostname(), "3003")
}

func publicBase(host, port string) string {
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func NormalizeImmichAPI(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("IMMICH_URL must be an absolute http(s) URL")
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	u.Path = strings.TrimRight(u.Path, "/")
	if !strings.HasSuffix(u.Path, "/api") {
		u.Path += "/api"
	}
	return u.String(), nil
}

func PublicImmichAPI(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

func env(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}

func findFrontend() string {
	for _, candidate := range []string{"app/dist", filepath.Join("..", "app", "dist")} {
		info, err := os.Stat(candidate)
		if err != nil || !info.IsDir() {
			continue
		}
		abs, err := filepath.Abs(candidate)
		if err != nil {
			return candidate
		}
		return abs
	}
	return ""
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, value)
	}
}
