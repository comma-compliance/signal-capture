package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"

	"golang.org/x/crypto/nacl/box"
)

type testKeys struct {
	signalPub, signalPriv, appPub, appPriv *[32]byte
}

func newTestKeys(t *testing.T) testKeys {
	t.Helper()
	signalPub, signalPriv, err := box.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	appPub, appPriv, err := box.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return testKeys{signalPub, signalPriv, appPub, appPriv}
}

func b64(key *[32]byte) string { return base64.StdEncoding.EncodeToString(key[:]) }

// sealFor encrypts a command for the Signal client with the given sender secret key,
// naming namedPub as app_public_key the way Rails does.
func sealFor(t *testing.T, k testKeys, senderPriv, namedPub *[32]byte, cmd map[string]interface{}) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(cmd)
	if err != nil {
		t.Fatal(err)
	}
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	sealed := box.Seal(nil, raw, &nonce, k.signalPub, senderPriv)
	return map[string]interface{}{
		"ciphertext":     base64.StdEncoding.EncodeToString(sealed),
		"nonce":          base64.StdEncoding.EncodeToString(nonce[:]),
		"app_public_key": b64(namedPub),
	}
}

func TestAppCommandRunsAnEncryptedAppCommand(t *testing.T) {
	k := newTestKeys(t)
	msg := sealFor(t, k, k.appPriv, k.appPub, map[string]interface{}{"type": "outbound_message"})

	got := appCommand(msg, b64(k.signalPriv), b64(k.appPub))

	if got == nil || got["type"] != "outbound_message" {
		t.Fatalf("an app-encrypted command must run, got %v", got)
	}
}

func TestAppCommandRejectsAnotherKeypair(t *testing.T) {
	k := newTestKeys(t)
	attackerPub, attackerPriv, err := box.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	msg := sealFor(t, k, attackerPriv, attackerPub, map[string]interface{}{"type": "disconnect"})

	if got := appCommand(msg, b64(k.signalPriv), b64(k.appPub)); got != nil {
		t.Fatalf("a command from another keypair must be dropped, got %v", got)
	}
}

func TestAppCommandRejectsPlaintextEncryptedOnlyCommands(t *testing.T) {
	k := newTestKeys(t)
	for _, msgType := range []string{"outbound_message", "request_qr_code", "pause_receiving", "unknown"} {
		msg := map[string]interface{}{"type": msgType}
		if got := appCommand(msg, b64(k.signalPriv), b64(k.appPub)); got != nil {
			t.Fatalf("plaintext %s must be dropped, got %v", msgType, got)
		}
	}
}

func TestAppCommandAcceptsThePlaintextCommandsRailsSends(t *testing.T) {
	k := newTestKeys(t)
	for _, msgType := range []string{"disconnect", "verification_message_received"} {
		msg := map[string]interface{}{"type": msgType, "data_action": msgType}
		if got := appCommand(msg, b64(k.signalPriv), b64(k.appPub)); got == nil {
			t.Fatalf("plaintext %s from Rails must still run", msgType)
		}
	}
}

func TestAppCommandDropsMessagesWithoutAType(t *testing.T) {
	k := newTestKeys(t)
	if got := appCommand(map[string]interface{}{"qr_code": "ABC"}, b64(k.signalPriv), b64(k.appPub)); got != nil {
		t.Fatalf("a page-only message must be dropped, got %v", got)
	}
	msg := sealFor(t, k, k.appPriv, k.appPub, map[string]interface{}{"reauth": true})
	if got := appCommand(msg, b64(k.signalPriv), b64(k.appPub)); got != nil {
		t.Fatalf("an encrypted message without a type must be dropped, got %v", got)
	}
}

func TestMalformedOutboundMessageIsSkippedWithoutExiting(t *testing.T) {
	// A zero Api has no Signal client: reaching SendMessage would panic and fail the test.
	a := &Api{}
	authCompleted := ""
	for _, cmd := range []map[string]interface{}{
		{"type": "outbound_message"},
		{"type": "outbound_message", "info": map[string]interface{}{"message": "hi"}},
		{"type": "outbound_message", "info": map[string]interface{}{"phone_number": "+1555"}},
	} {
		a.processMessageByType(cmd, nil, nil, &authCompleted, "room", "+15550001")
	}
}
