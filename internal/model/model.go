package model

import "time"

type AuthType string

const (
	AuthPassword AuthType = "password"
	AuthKey      AuthType = "key"
	AuthAgent    AuthType = "agent"
)

type TunnelType string

const (
	TunnelLocal   TunnelType = "local"
	TunnelRemote  TunnelType = "remote"
	TunnelDynamic TunnelType = "dynamic"
)

type ServerStatus string

const (
	StatusIdle          ServerStatus = "idle"
	StatusConnecting    ServerStatus = "connecting"
	StatusConnected     ServerStatus = "connected"
	StatusReconnecting  ServerStatus = "reconnecting"
	StatusFailed        ServerStatus = "failed"
	StatusDisconnecting ServerStatus = "disconnecting"
)

type TunnelStatus string

const (
	TunnelOff       TunnelStatus = "off"
	TunnelListening TunnelStatus = "listening"
	TunnelError     TunnelStatus = "error"
)

type LogLevel string

const (
	LogDebug LogLevel = "debug"
	LogInfo  LogLevel = "info"
	LogWarn  LogLevel = "warn"
	LogError LogLevel = "error"
)

type Group struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Sort  int    `json:"sort"`
}

type Auth struct {
	Type           AuthType `json:"type"`
	Password       string   `json:"password,omitempty"`
	PasswordRef    string   `json:"passwordRef,omitempty"`
	KeyPath        string   `json:"keyPath,omitempty"`
	KeyMaterial    string   `json:"keyMaterial,omitempty"`
	KeyMaterialRef string   `json:"keyMaterialRef,omitempty"`
	Passphrase     string   `json:"passphrase,omitempty"`
	PassphraseRef  string   `json:"passphraseRef,omitempty"`
	UseAgent       bool     `json:"useAgent"`
}

type Launch struct {
	Kind     string   `json:"kind"` // none | browser | command
	URLOrCmd string   `json:"urlOrCmd"`
	Args     []string `json:"args,omitempty"`
}

type HealthCheck struct {
	Enabled  bool   `json:"enabled"`
	Kind     string `json:"kind"` // tcp | http
	HTTPPath string `json:"httpPath,omitempty"`
	Interval int    `json:"intervalSec"`
	Timeout  int    `json:"timeoutSec"`
}

type Server struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	GroupID      string        `json:"groupId,omitempty"`
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	User         string        `json:"user"`
	Auth         Auth          `json:"auth"`
	JumpIDs      []string      `json:"jumpIds,omitempty"`
	KeepaliveSec int           `json:"keepaliveSec"`
	TimeoutSec   int           `json:"timeoutSec"`
	AutoConnect  bool          `json:"autoConnect"`
	Tags         []string      `json:"tags,omitempty"`
	Notes        string        `json:"notes,omitempty"`
	Color        string        `json:"color,omitempty"`
	CreatedAt    time.Time     `json:"createdAt"`
	UpdatedAt    time.Time     `json:"updatedAt"`
	LastConnectedAt *time.Time `json:"lastConnectedAt,omitempty"`
}

type Tunnel struct {
	ID         string      `json:"id"`
	ServerID   string      `json:"serverId"`
	Name       string      `json:"name"`
	Type       TunnelType  `json:"type"`
	Enabled    bool        `json:"enabled"`
	BindAddr   string      `json:"bindAddr"`
	LocalPort  int         `json:"localPort"`
	RemoteHost string      `json:"remoteHost,omitempty"`
	RemotePort int         `json:"remotePort,omitempty"`
	Launch     Launch      `json:"launch"`
	Health     HealthCheck `json:"healthCheck"`
	Notes      string      `json:"notes,omitempty"`
}

type SceneItem struct {
	ServerID  string   `json:"serverId"`
	TunnelIDs []string `json:"tunnelIds,omitempty"` // empty = all
	All       bool     `json:"all"`
}

type Scene struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	IsDefault bool        `json:"isDefault"`
	Items     []SceneItem `json:"items"`
}

type AppSettings struct {
	Lang               string `json:"lang"`
	Theme              string `json:"theme"` // dark | light | system
	StartOnLogin       bool   `json:"startOnLogin"`
	CloseToTray        bool   `json:"closeToTray"`
	NotifyDisconnect   bool   `json:"notifyDisconnect"`
	NotifyReconnect    bool   `json:"notifyReconnect"`
	DefaultKeepalive   int    `json:"defaultKeepaliveSec"`
	DefaultBind        string `json:"defaultBind"`
	LogRetentionDays   int    `json:"logRetentionDays"`
	UpdateRepo         string `json:"updateRepo"`
}

type Config struct {
	Version     int         `json:"version"`
	Groups      []Group     `json:"groups"`
	Servers     []Server    `json:"servers"`
	Tunnels     []Tunnel    `json:"tunnels"`
	Scenes      []Scene     `json:"scenes"`
	Settings    AppSettings `json:"settings"`
	LastRunning []string    `json:"lastRunning"`
	ActiveScene string      `json:"activeScene,omitempty"`
}

type TunnelRuntime struct {
	ID        string       `json:"id"`
	Status    TunnelStatus `json:"status"`
	LocalPort int          `json:"localPort"`
	Conns     int          `json:"conns"`
	BytesIn   int64        `json:"bytesIn"`
	BytesOut  int64        `json:"bytesOut"`
	Error     string       `json:"error,omitempty"`
	Healthy   *bool        `json:"healthy,omitempty"`
}

type ServerRuntime struct {
	ID          string          `json:"id"`
	Status      ServerStatus    `json:"status"`
	Error       string          `json:"error,omitempty"`
	ErrorCode   string          `json:"errorCode,omitempty"`
	RTTMs       int             `json:"rttMs"`
	ConnectedAt *time.Time      `json:"connectedAt,omitempty"`
	Attempt     int             `json:"attempt"`
	Tunnels     []TunnelRuntime `json:"tunnels"`
}

type RuntimeSnapshot struct {
	Servers     []ServerRuntime `json:"servers"`
	ActiveScene string          `json:"activeScene,omitempty"`
}

type LogEvent struct {
	TS       time.Time `json:"ts"`
	Level    LogLevel  `json:"level"`
	ServerID string    `json:"serverId,omitempty"`
	TunnelID string    `json:"tunnelId,omitempty"`
	Code     string    `json:"code"`
	Message  string    `json:"message"`
}

type HostKeyPrompt struct {
	ServerID    string `json:"serverId"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Algo        string `json:"algo"`
	Fingerprint string `json:"fingerprint"`
	Changed     bool   `json:"changed"`
}

type TestResult struct {
	OK      bool   `json:"ok"`
	Step    string `json:"step"`
	Message string `json:"message"`
	Latency int    `json:"latencyMs"`
}

type ImportResult struct {
	Servers []Server `json:"servers"`
	Tunnels []Tunnel `json:"tunnels"`
	Groups  []Group  `json:"groups,omitempty"`
	Message string   `json:"message"`
}

type KnownHost struct {
	Host        string `json:"host"`
	Algo        string `json:"algo"`
	Fingerprint string `json:"fingerprint"`
}

type UpdateInfo struct {
	Current     string `json:"current"`
	Latest      string `json:"latest"`
	URL         string `json:"url"`
	Available   bool   `json:"available"`
	Notes       string `json:"notes"`
}

func DefaultSettings() AppSettings {
	return AppSettings{
		Lang:             "zh-CN",
		Theme:            "dark",
		CloseToTray:      true,
		NotifyDisconnect: true,
		NotifyReconnect:  true,
		DefaultKeepalive: 20,
		DefaultBind:      "127.0.0.1",
		LogRetentionDays: 14,
		UpdateRepo:       "",
	}
}

func DefaultConfig() Config {
	return Config{
		Version:  1,
		Groups:   []Group{},
		Servers:  []Server{},
		Tunnels:  []Tunnel{},
		Scenes:   []Scene{},
		Settings: DefaultSettings(),
	}
}

func SanitizeAuth(a Auth) Auth {
	a.Password = ""
	a.KeyMaterial = ""
	a.Passphrase = ""
	return a
}

func SanitizeServer(s Server) Server {
	s.Auth = SanitizeAuth(s.Auth)
	return s
}
