package k8smgmt

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"net/url"
	"strings"

	"github.com/dougong/dougong/backend/internal/i18n"
	"gopkg.in/yaml.v3"
)

// resolvedConfig 是解析后的连接参数。字段都不进入 JSON 响应。
type resolvedConfig struct {
	server      string
	contextName string
	token       string
	caPEM       []byte
	clientCert  tls.Certificate
	hasClient   bool
}

type kubeDoc struct {
	CurrentContext string `yaml:"current-context"`
	Clusters       []struct {
		Name    string `yaml:"name"`
		Cluster struct {
			Server string `yaml:"server"`
			CAData string `yaml:"certificate-authority-data"`
			CAFile string `yaml:"certificate-authority"`
		} `yaml:"cluster"`
	} `yaml:"clusters"`
	Contexts []struct {
		Name    string `yaml:"name"`
		Context struct {
			Cluster string `yaml:"cluster"`
			User    string `yaml:"user"`
		} `yaml:"context"`
	} `yaml:"contexts"`
	Users []struct {
		Name string `yaml:"name"`
		User struct {
			Token    string    `yaml:"token"`
			CertData string    `yaml:"client-certificate-data"`
			KeyData  string    `yaml:"client-key-data"`
			CertFile string    `yaml:"client-certificate"`
			KeyFile  string    `yaml:"client-key"`
			Exec     *struct{} `yaml:"exec"`
			AuthProv *struct{} `yaml:"auth-provider"`
		} `yaml:"user"`
	} `yaml:"users"`
}

func parseKubeconfig(raw string) (resolvedConfig, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return resolvedConfig{}, errK8sBad.WithData(map[string]any{"reason": i18n.B("内容是空的", "Content is empty")})
	}
	if len(raw) > 256*1024 {
		return resolvedConfig{}, errK8sBad.WithData(map[string]any{"reason": i18n.B("内容超过 256KB", "Content exceeds 256KB")})
	}
	var doc kubeDoc
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return resolvedConfig{}, errK8sBad.WithData(map[string]any{"reason": i18n.B("不是合法的 YAML", "Not valid YAML")})
	}
	ctxName, clusterName, userName, err := pickContext(doc)
	if err != nil {
		return resolvedConfig{}, err
	}
	server, caPEM, err := pickCluster(doc, clusterName)
	if err != nil {
		return resolvedConfig{}, err
	}
	token, cert, hasClient, err := pickUser(doc, userName)
	if err != nil {
		return resolvedConfig{}, err
	}
	if err := validateServer(server); err != nil {
		return resolvedConfig{}, err
	}
	return resolvedConfig{
		server: server, contextName: ctxName, token: token,
		caPEM: caPEM, clientCert: cert, hasClient: hasClient,
	}, nil
}

func pickContext(doc kubeDoc) (ctxName, clusterName, userName string, err error) {
	ctxName = strings.TrimSpace(doc.CurrentContext)
	if ctxName == "" {
		if len(doc.Contexts) == 1 {
			ctxName = strings.TrimSpace(doc.Contexts[0].Name)
		} else {
			return "", "", "", errK8sBad.WithData(map[string]any{"reason": i18n.B("没有 current-context", "Missing current-context")})
		}
	}
	for _, c := range doc.Contexts {
		if strings.TrimSpace(c.Name) == ctxName {
			return ctxName, strings.TrimSpace(c.Context.Cluster), strings.TrimSpace(c.Context.User), nil
		}
	}
	return "", "", "", errK8sBad.WithData(map[string]any{"reason": i18n.B("找不到 current-context 对应的上下文", "Cannot find the context for current-context")})
}

func pickCluster(doc kubeDoc, name string) (server string, caPEM []byte, err error) {
	for _, c := range doc.Clusters {
		if strings.TrimSpace(c.Name) != name {
			continue
		}
		server = strings.TrimSpace(c.Cluster.Server)
		if strings.TrimSpace(c.Cluster.CAFile) != "" && strings.TrimSpace(c.Cluster.CAData) == "" {
			return "", nil, errK8sBad.WithData(map[string]any{
				"reason": i18n.B("请使用带 certificate-authority-data 的 kubeconfig，面板不读取本机证书文件路径",
					"Use a kubeconfig with certificate-authority-data; the panel does not read local certificate file paths")})
		}
		if strings.TrimSpace(c.Cluster.CAData) != "" {
			caPEM, err = decodeData(c.Cluster.CAData)
			if err != nil || !strings.Contains(string(caPEM), "BEGIN CERTIFICATE") {
				return "", nil, errK8sBad.WithData(map[string]any{"reason": i18n.B("certificate-authority-data 无法解析", "Cannot parse certificate-authority-data")})
			}
		}
		return server, caPEM, nil
	}
	return "", nil, errK8sBad.WithData(map[string]any{"reason": i18n.B("找不到集群地址", "Cannot find cluster server address")})
}

func pickUser(doc kubeDoc, name string) (token string, cert tls.Certificate, hasClient bool, err error) {
	for _, u := range doc.Users {
		if strings.TrimSpace(u.Name) != name {
			continue
		}
		if strings.TrimSpace(u.User.CertFile) != "" || strings.TrimSpace(u.User.KeyFile) != "" {
			if strings.TrimSpace(u.User.CertData) == "" && strings.TrimSpace(u.User.Token) == "" {
				return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{
					"reason": i18n.B("请使用 client-certificate-data 或 token，面板不读取本机证书文件路径",
						"Use client-certificate-data or a token; the panel does not read local certificate file paths")})
			}
		}
		token = strings.TrimSpace(u.User.Token)
		certData := strings.TrimSpace(u.User.CertData)
		keyData := strings.TrimSpace(u.User.KeyData)
		if certData != "" || keyData != "" {
			if certData == "" || keyData == "" {
				return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{
					"reason": i18n.B("客户端证书和私钥需要成对出现", "Client certificate and private key must be provided as a pair")})
			}
			certPEM, err1 := decodeData(certData)
			keyPEM, err2 := decodeData(keyData)
			if err1 != nil || err2 != nil {
				return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{
					"reason": i18n.B("客户端证书或私钥无法解析", "Cannot parse client certificate or private key")})
			}
			pair, err3 := tls.X509KeyPair(certPEM, keyPEM)
			if err3 != nil {
				return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{
					"reason": i18n.B("客户端证书和私钥不匹配", "Client certificate and private key do not match")})
			}
			hasClient = true
			cert = pair
		}
		if token == "" && !hasClient {
			if u.User.Exec != nil || u.User.AuthProv != nil {
				return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{
					"reason": i18n.B("这种 kubeconfig 使用了命令或插件登录，面板只支持证书或 token",
						"This kubeconfig uses command or plugin authentication; the panel only supports certificates or tokens")})
			}
			return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{
				"reason": i18n.B("缺少 token 或客户端证书", "Missing token or client certificate")})
		}
		return token, cert, hasClient, nil
	}
	return "", tls.Certificate{}, false, errK8sBad.WithData(map[string]any{"reason": i18n.B("找不到用户凭据", "Cannot find user credentials")})
}

func validateServer(server string) error {
	u, err := url.Parse(server)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return errK8sBad.WithData(map[string]any{"reason": i18n.B("server 必须是 http 或 https 地址，且不能在地址里带账号",
			"server must be an http or https address without embedded credentials")})
	}
	return nil
}

func decodeData(s string) ([]byte, error) {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', ' ', '\t':
			return -1
		default:
			return r
		}
	}, s)
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

func (cfg resolvedConfig) trustPool() *x509.CertPool {
	if len(cfg.caPEM) == 0 {
		return nil
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(cfg.caPEM) {
		return nil
	}
	return pool
}
