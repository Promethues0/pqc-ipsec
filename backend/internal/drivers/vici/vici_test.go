package vici

import (
	"strings"
	"testing"

	"github.com/zhulong/ipsec-gateway-backend/internal/model"
)

func TestIKEProposal_GMHybridPQC(t *testing.T) {
	p := model.Policy{IKEEnc: "SM4", IKEAuth: "SM3", IKEPRF: "SM3", DHGroup: "19", PQCGroup: "mlkem768"}
	if got := IKEProposal(p); got != "sm4-sm3-prfsm3-ecp256-ke1_mlkem768" {
		t.Fatalf("GM+PQC hybrid proposal = %q", got)
	}
}

func TestIKEProposal_NoPQC(t *testing.T) {
	p := model.Policy{IKEEnc: "SM4", IKEAuth: "SM3", DHGroup: "18"}
	if got := IKEProposal(p); got != "sm4-sm3-modp8192" {
		t.Fatalf("no-PQC proposal = %q", got)
	}
}

func TestESPProposal_PFSWithPQC(t *testing.T) {
	p := model.Policy{ESPEnc: "SM4", ESPAuth: "SM3", PFS: true, PFSGroup: "19", PQCGroup: "mlkem1024"}
	if got := ESPProposal(p); got != "sm4-sm3-ecp256-ke1_mlkem1024" {
		t.Fatalf("ESP PFS+PQC = %q", got)
	}
	// no PFS → no DH/KE
	p2 := model.Policy{ESPEnc: "AES256", ESPAuth: "SHA256"}
	if got := ESPProposal(p2); got != "aes256-sha256" {
		t.Fatalf("ESP no-PFS = %q", got)
	}
}

func TestValidate_PQC(t *testing.T) {
	base := model.Policy{Name: "gw1", IKEEnc: "SM4", IKEAuth: "SM3", DHGroup: "19", ESPEnc: "SM4", ESPAuth: "SM3"}

	ok := base
	ok.PQCGroup, ok.IKEVersion = "mlkem768", "V2"
	if err := Validate(ok); err != nil {
		t.Fatalf("valid GM+PQC V2 rejected: %v", err)
	}

	v1 := base
	v1.PQCGroup, v1.IKEVersion = "mlkem768", "V1" // PQC needs IKEv2
	if Validate(v1) == nil {
		t.Fatal("expected error: PQC on IKEv1")
	}

	bad := base
	bad.PQCGroup = "kyber512" // unsupported strength
	if Validate(bad) == nil {
		t.Fatal("expected error: unsupported PQC strength")
	}

	inj := base
	inj.PeerID = "x\"\n}evil" // config injection
	if Validate(inj) == nil {
		t.Fatal("expected error: unsafe chars in peerId")
	}
}

func TestRender_ContainsPQCProposal(t *testing.T) {
	p := model.Policy{
		Name: "gm-pq", LocalAddr: "1.1.1.1", PeerAddr: "2.2.2.2", SrcTS: "10.0.0.0/24", DstTS: "10.1.0.0/24",
		Auth: "sm2", LocalCert: "gw-a.crt", CACert: "ca.crt", LocalID: "gwa", PeerID: "gwb",
		IKEVersion: "V2", IKEEnc: "SM4", IKEAuth: "SM3", IKEPRF: "SM3", DHGroup: "19", PQCGroup: "mlkem768",
		ESPEnc: "SM4", ESPAuth: "SM3", PFS: true,
	}
	conf := RenderSwanctlConf(p)
	if !strings.Contains(conf, "proposals = sm4-sm3-prfsm3-ecp256-ke1_mlkem768") {
		t.Fatalf("missing PQC IKE proposal in conf:\n%s", conf)
	}
	if !strings.Contains(conf, "certs = gw-a.crt") || !strings.Contains(conf, "cacerts = ca.crt") {
		t.Fatalf("missing SM2 cert lines:\n%s", conf)
	}
}

func TestAHProposal_ESPAH(t *testing.T) {
	p := model.Policy{
		Name: "x", LocalAddr: "1.1.1.1", PeerAddr: "2.2.2.2", SrcTS: "10.0.0.0/24", DstTS: "10.1.0.0/24",
		Auth: "psk", LocalID: "a", PeerID: "b", IKEVersion: "V2",
		IKEEnc: "AES256", IKEAuth: "SHA256", DHGroup: "14", ESPEnc: "AES256", ESPAuth: "SHA256", Proto: "ESP+AH",
	}
	if got := AHProposal(p); got != "sha256" {
		t.Fatalf("AH proposal = %q, want sha256", got)
	}
	if conf := RenderSwanctlConf(p); !strings.Contains(conf, "ah_proposals = sha256") {
		t.Fatalf("ESP+AH must render ah_proposals:\n%s", conf)
	}
	p.Proto = "ESP"
	if strings.Contains(RenderSwanctlConf(p), "ah_proposals") {
		t.Fatal("plain ESP must not render ah_proposals")
	}
}
