package sub

import "strings"

type Protocol string

const (
	ProtoAmneziaWG   Protocol = "AmneziaWG"
	ProtoVLESS       Protocol = "VLESS"
	ProtoVLESSTLS    Protocol = "VLESS+TLS"
	ProtoVLESSRealty Protocol = "VLESS+Reality"
	ProtoTrojan      Protocol = "Trojan+TLS"
	ProtoHysteria2   Protocol = "Hysteria 2"
	ProtoShadowsocks Protocol = "Shadowsocks"
	ProtoVMess       Protocol = "VMess"
)

type AWGParams struct {
	Jc   string `json:"jc,omitempty"`
	Jmin string `json:"jmin,omitempty"`
	Jmax string `json:"jmax,omitempty"`
	S1   string `json:"s1,omitempty"`
	S2   string `json:"s2,omitempty"`
	S3   string `json:"s3,omitempty"`
	S4   string `json:"s4,omitempty"`
	H1   string `json:"h1,omitempty"`
	H2   string `json:"h2,omitempty"`
	H3   string `json:"h3,omitempty"`
	H4   string `json:"h4,omitempty"`
	I1   string `json:"i1,omitempty"`
	I2   string `json:"i2,omitempty"`
	I3   string `json:"i3,omitempty"`
	I4   string `json:"i4,omitempty"`
	I5   string `json:"i5,omitempty"`
}

type Server struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Protocol Protocol `json:"protocol"`
	Address  string   `json:"address"`
	Port     int      `json:"port"`
	Region   string   `json:"region,omitempty"`
	Flag     string   `json:"flag,omitempty"`

	UUID        string `json:"uuid,omitempty"`
	Password    string `json:"password,omitempty"`
	Flow        string `json:"flow,omitempty"`
	Encryption  string `json:"encryption,omitempty"`
	Network     string `json:"network,omitempty"`
	TLS         bool   `json:"tls,omitempty"`
	SNI         string `json:"sni,omitempty"`
	PublicKey   string `json:"publicKey,omitempty"`
	ShortID     string `json:"shortId,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Path        string `json:"path,omitempty"`
	Host        string `json:"host,omitempty"`
	Extra       string `json:"extra,omitempty"`
	ALPN        string `json:"alpn,omitempty"`
	// Hysteria2 obfuscation (salamander).
	Obfs         string `json:"obfs,omitempty"`
	ObfsPassword string `json:"obfsPassword,omitempty"`

	PrivateKey      string     `json:"privateKey,omitempty"`
	PresharedKey    string     `json:"presharedKey,omitempty"`
	ServerPublicKey string     `json:"serverPublicKey,omitempty"`
	LocalAddress    string     `json:"localAddress,omitempty"`
	MTU             int        `json:"mtu,omitempty"`
	AWG             *AWGParams `json:"awg,omitempty"`
	DNS             string     `json:"dns,omitempty"`
}

func (s Server) IsAmnezia() bool { return s.Protocol == ProtoAmneziaWG }

func (s Server) IsReality() bool {
	return s.Protocol == ProtoVLESSRealty || s.PublicKey != ""
}

func (s Server) UsesTLS() bool {
	switch s.Protocol {
	case ProtoVLESSTLS, ProtoVLESSRealty, ProtoTrojan, ProtoHysteria2:
		return true
	}
	return s.TLS || s.PublicKey != ""
}

func (s Server) Transport() string { return strings.ToLower(s.Network) }
