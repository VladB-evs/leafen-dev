package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A tab left at an address that no longer reaches the server goes on at the
// server's new address once its person enters it (web/src/lib/addressCarry.ts),
// with its sign-in, what it kept and a device code made there. Before any of
// that leaves the tab, the address shows it is this same server, by what no
// other server can do: the tab's sign-in token is signed with a key only this
// server holds, so only this server can make that signature again from the
// token's claims, and it answers the tab's fresh question keyed by it. The
// tab sends the claims alone — never the signature, which is what signs it in
// — and checks the answer with the signature it has. The server answers only
// for an address of its own (serverOwnAddresses, or the very address the
// request came in on): an address in between that hands the question on to
// the server is refused, as the server names its own address, not that one.
// A value anyone can read — the data's epoch at /health — proves nothing, as
// any address can answer with the real one.

const (
	addressProofPath    = "/auth/address-proof"
	addressProofContext = "leafen-address-proof/1"
	// errorCodeAddressProofRefused answers an address that isn't this server's own.
	errorCodeAddressProofRefused = "LEAFEN_ADDRESS_PROOF_REFUSED"
)

type addressProofInput struct {
	// Claims are the sign-in token's first two parts, without its signature.
	Claims string `json:"claims"`
	Nonce  string `json:"nonce"`
	// Origin is the address the tab was given, as it asks there.
	Origin string `json:"origin"`
}

type addressProofAnswer struct {
	Proof string `json:"proof"`
}

func registerAddressProofRoute(event *core.ServeEvent) {
	event.Router.POST(apiRoot+addressProofPath, answerAddressProof)
}

// addressProofMessage is what the proof signs: the address the tab asks at and its question.
func addressProofMessage(origin, nonce string) []byte {
	return []byte(addressProofContext + "\n" + origin + "\n" + nonce)
}

// plainOrigin says whether a value is an origin alone: http or https, a host, nothing after.
func plainOrigin(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" &&
		parsed.User == nil && parsed.Path == "" && parsed.RawQuery == "" && parsed.Fragment == "" && !strings.HasSuffix(value, "/")
}

// addressIsOwn says whether the tab's address is one of the server's own, or
// the address this request's connection came in on (requestHostIsConnection),
// which no one in between can write.
func addressIsOwn(event *core.RequestEvent, origin string) bool {
	own := serverOwnAddresses(event.App)
	if requestHostIsConnection(event.Request) {
		scheme := "http"
		if event.Request.TLS != nil {
			scheme = "https"
		}
		own[addressKey(scheme+"://"+event.Request.Host)] = true
	}
	return own[addressKey(origin)]
}

// signatureOfClaims is the signature this server gives a sign-in token with
// these claims, and the token they make with it; "" when they name no
// account here, or aren't a token's, and an error when the account couldn't
// be read.
func signatureOfClaims(app core.App, claims string) ([]byte, string, error) {
	header, payload, found := strings.Cut(claims, ".")
	if !found || strings.Contains(payload, ".") || len(claims) > 4096 {
		return nil, "", nil
	}
	said := struct {
		Algorithm string `json:"alg"`
	}{}
	named := struct {
		ID         string `json:"id"`
		Collection string `json:"collectionId"`
	}{}
	if decoded, err := base64.RawURLEncoding.DecodeString(header); err != nil || json.Unmarshal(decoded, &said) != nil || said.Algorithm != "HS256" {
		return nil, "", nil
	}
	if decoded, err := base64.RawURLEncoding.DecodeString(payload); err != nil || json.Unmarshal(decoded, &named) != nil ||
		named.ID == "" || named.Collection == "" {
		return nil, "", nil
	}
	collection, err := app.FindCachedCollectionByNameOrId(named.Collection)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil
	} else if err != nil {
		return nil, "", err
	}
	if !collection.IsAuth() || collection.Name != "users" {
		return nil, "", nil
	}
	record, err := app.FindRecordById(collection, named.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", nil
	} else if err != nil {
		return nil, "", err
	}
	mac := hmac.New(sha256.New, []byte(record.TokenKey()+collection.AuthToken.Secret))
	mac.Write([]byte(claims))
	signature := mac.Sum(nil)
	return signature, claims + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// answerAddressProof answers a tab's question at an address it was given, as above.
func answerAddressProof(event *core.RequestEvent) error {
	input := addressProofInput{}
	_ = event.BindBody(&input)
	if len(input.Nonce) < 16 || len(input.Nonce) > 128 || strings.ContainsAny(input.Nonce, "\r\n") || !plainOrigin(input.Origin) {
		return apiError(event, http.StatusBadRequest, errorCodeInvalidInput, "Ask with the address and a question of 16 to 128 characters.")
	}
	event.Response.Header().Set("Cache-Control", "no-store")
	if !addressIsOwn(event, input.Origin) {
		return apiError(event, http.StatusForbidden, errorCodeAddressProofRefused, "That address isn't this server's.")
	}
	signature, token, err := signatureOfClaims(event.App, input.Claims)
	if err != nil {
		return apiErrorFrom(event, http.StatusServiceUnavailable, errorCodeAuthSessionUnavailable, "Couldn't check the login state.", err)
	}
	if token == "" {
		return authSessionInvalidAPIError(event)
	}
	record, err := event.App.FindAuthRecordByToken(token, core.TokenTypeAuth)
	if err != nil {
		return authSessionInvalidAPIError(event)
	}
	if _, err := activeBrowserSessionID(event.App, token, record.Id); errors.Is(err, errAuthSessionInvalid) {
		return authSessionInvalidAPIError(event)
	} else if err != nil {
		return apiErrorFrom(event, http.StatusServiceUnavailable, errorCodeAuthSessionUnavailable, "Couldn't check the login state.", err)
	}
	mac := hmac.New(sha256.New, signature)
	mac.Write(addressProofMessage(input.Origin, input.Nonce))
	return event.JSON(http.StatusOK, addressProofAnswer{Proof: base64.RawURLEncoding.EncodeToString(mac.Sum(nil))})
}
