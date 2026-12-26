package panel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dougong/dougong/backend/internal/adapter/acme"
	"github.com/dougong/dougong/backend/internal/errcode"
)

type fakeDNS struct {
	provider string
	token    string
	err      error
}

func (f fakeDNS) DNSCredentialMaterial(context.Context, int64) (string, acme.DnsCredential, error) {
	if f.err != nil {
		return "", acme.DnsCredential{}, f.err
	}
	return f.provider, acme.DnsCredential{APIToken: f.token}, nil
}

func TestPanelCertWildcardRequiresDNS01(t *testing.T) {
	env := newAcmeTestEnv(t, `server {
    listen 80;
    server_name _;
}
`)
	ctx := context.Background()
	env.bindDomain(t, "*.example.com")
	env.acme.result = issueResultOf(time.Now())
	_, err := env.svc.RequestCert(ctx, adminActor(), CertRequestInput{Challenge: "http_01"})
	var ec *errcode.Error
	if !errors.As(err, &ec) || ec.Symbol() != "AUTH_012" {
		t.Fatalf("wildcard http-01 err = %v", err)
	}
	if env.acme.calls != 0 || env.nginx.reloads != 0 {
		t.Fatalf("http-01 must not run, calls=%d reloads=%d", env.acme.calls, env.nginx.reloads)
	}
	_, err = env.svc.RequestCert(ctx, adminActor(), CertRequestInput{Challenge: "dns_01", DNSCredentialID: 4})
	if !errors.As(err, &ec) || ec.Symbol() != "PANEL_008" {
		t.Fatalf("unwired dns source err = %v", err)
	}
	env.svc.SetDnsCredentialSource(fakeDNS{provider: "cloudflare", token: "tok"})
	if _, err := env.svc.RequestCert(ctx, adminActor(), CertRequestInput{Challenge: "dns_01", DNSCredentialID: 4}); err != nil {
		t.Fatal(err)
	}
	if env.acme.dnsCalls != 1 || env.acme.dnsProvider != "cloudflare" || env.acme.dnsToken != "tok" || env.acme.calls != 0 {
		t.Fatalf("dns issue = %+v", env.acme)
	}
	if env.nginx.reloads != 0 {
		t.Fatal("dns-01 must not inject an http challenge")
	}
	status, err := env.svc.CertStatus(ctx)
	if err != nil || status.Acme.Challenge != ChallengeDNS01 || status.Acme.DNSCredentialID == nil || *status.Acme.DNSCredentialID != 4 {
		t.Fatalf("status acme = %+v err=%v", status.Acme, err)
	}
	reason := "try again"
	if err := env.svc.st.Cert().UpdateAcmeResult(ctx, nil, nil, nil, &reason, time.Now()); err != nil {
		t.Fatal(err)
	}
	env.acme.dnsCalls = 0
	if _, err := env.svc.RetryRenewal(ctx, adminActor()); err != nil {
		t.Fatal(err)
	}
	if env.acme.dnsCalls != 1 || env.acme.calls != 0 {
		t.Fatalf("renewal must reuse dns-01, calls=%d dns=%d", env.acme.calls, env.acme.dnsCalls)
	}
}
