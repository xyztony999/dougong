package panel

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/dougong/dougong/backend/internal/adapter/acme"
	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
)

type panelChallengeRecord struct {
	Challenge       string `json:"challenge"`
	DNSCredentialID int64  `json:"dnsCredentialId,omitempty"`
	Domain          string `json:"domain,omitempty"`
}

func domainIsWildcard(domain string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(domain)), "*.")
}

func normalizePanelChallenge(domain string, req CertRequestInput) (string, int64, *errcode.Error) {
	ch := strings.TrimSpace(req.Challenge)
	if ch == "" {
		ch = ChallengePanelCert
	}
	switch ch {
	case ChallengePanelCert, ChallengeDNS01:
	default:
		return "", 0, errcode.ErrValidation.WithFields(errcode.Field("challenge",
			"挑战方式只能是 http_01 或 dns_01", "Challenge must be http_01 or dns_01"))
	}
	if domainIsWildcard(domain) && ch != ChallengeDNS01 {
		return "", 0, errcode.ErrValidation.WithFields(errcode.Field("challenge",
			"通配符域名只能使用 DNS-01", "Wildcard domains can only use DNS-01"))
	}
	if ch == ChallengeDNS01 && req.DNSCredentialID <= 0 {
		return "", 0, errcode.ErrValidation.WithFields(errcode.Field("dnsCredentialId",
			"请选择 DNS 凭据", "Please select a DNS credential"))
	}
	if ch != ChallengeDNS01 {
		return ch, 0, nil
	}
	return ch, req.DNSCredentialID, nil
}

func (s *Service) loadPanelChallenge() (string, int64) {
	if s.challengeFile == "" {
		return ChallengePanelCert, 0
	}
	b, err := os.ReadFile(s.challengeFile)
	if err != nil {
		return ChallengePanelCert, 0
	}
	var rec panelChallengeRecord
	if json.Unmarshal(b, &rec) != nil || (rec.Challenge != ChallengeDNS01 && rec.Challenge != ChallengePanelCert) {
		return ChallengePanelCert, 0
	}
	if rec.Challenge != ChallengeDNS01 {
		return ChallengePanelCert, 0
	}
	return ChallengeDNS01, rec.DNSCredentialID
}

func (s *Service) savePanelChallenge(challenge string, credID int64, domain string) {
	if s.challengeFile == "" {
		return
	}
	rec := panelChallengeRecord{Challenge: challenge, Domain: domain}
	if challenge == ChallengeDNS01 {
		rec.DNSCredentialID = credID
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return
	}
	_ = os.WriteFile(s.challengeFile, b, 0o600)
}

func (s *Service) runDNS01(ctx context.Context, domain string, credID int64) (*acme.IssueResult, *errcode.Error) {
	if s.acme == nil {
		return nil, errcode.ErrPanelNginxUnavailable.WithData(ReasonData{
			Reason: i18n.B("面板证书 ACME 通道未装配", "The panel certificate ACME channel is not configured"),
		})
	}
	if credID <= 0 {
		return nil, errcode.ErrValidation.WithFields(errcode.Field("dnsCredentialId",
			"请选择 DNS 凭据", "Please select a DNS credential"))
	}
	if s.dnsCreds == nil {
		return nil, errcode.ErrPanelNginxUnavailable.WithData(ReasonData{
			Reason: i18n.B("DNS 凭据通道未装配", "The DNS credential channel is not configured"),
		})
	}
	provider, cred, err := s.dnsCreds.DNSCredentialMaterial(ctx, credID)
	if err != nil {
		var ec *errcode.Error
		if errors.As(err, &ec) {
			return nil, ec
		}
		return nil, errcode.ErrPanelAcmeFailed.WithData(ReasonData{
			Reason: i18n.B("读取 DNS 凭据失败", "Failed to read DNS credential"),
		})
	}
	acmeMu.Lock()
	defer acmeMu.Unlock()
	actx, cancel := context.WithTimeout(ctx, AcmeTimeout)
	defer cancel()
	res, ierr := s.acme.IssueDNS(actx, []string{domain}, provider, cred)
	if ierr != nil {
		return nil, errcode.ErrPanelAcmeFailed.WithData(ReasonData{Reason: ierr.Error()})
	}
	return res, nil
}
