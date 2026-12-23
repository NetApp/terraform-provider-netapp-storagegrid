package interfaces

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const testClientCertificateID = "12345678-1234-1234-1234-1234567890ab"

func manyClientCertificates(count int) []map[string]interface{} {
	certs := make([]map[string]interface{}, count)
	for index := 0; index < count; index++ {
		certs[index] = map[string]interface{}{
			"id":              fmt.Sprintf("00000000-0000-0000-0000-%012d", index),
			"displayName":     fmt.Sprintf("cert-%d", index),
			"publicKey":       "-----BEGIN CERTIFICATE-----\nMIIB...\n-----END CERTIFICATE-----",
			"allowPrometheus": index%2 == 0,
		}
	}
	return certs
}

// listClientCertificates returns an HTTP handler that serves paginated client certificates like StorageGRID.
func listClientCertificates(certs []map[string]interface{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 20
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		start := 0
		if marker := r.URL.Query().Get("marker"); marker != "" {
			for index, cert := range certs {
				if cert["id"] == marker {
					start = index + 1
					break
				}
			}
		}
		end := start + limit
		if end > len(certs) {
			end = len(certs)
		}
		page := make([]interface{}, 0, end-start)
		for _, cert := range certs[start:end] {
			page = append(page, cert)
		}
		writeFakeEnvelope(w, http.StatusOK, page)
	}
}

func TestGetClientCertificateByID(t *testing.T) {
	grid, client, errorHandler, diags := newTestEnv(t)
	grid.handle("/api/v4/grid/client-certificates/", func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/api/v4/grid/client-certificates/") {
		case testClientCertificateID:
			response := `{"id":"12345678-1234-1234-1234-1234567890ab","displayName":"prometheus-client",` +
				`"publicKey":"-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----",` +
				`"allowPrometheus":true,"aFutureField":1}`
			var cert map[string]interface{}
			if err := json.Unmarshal([]byte(response), &cert); err != nil {
				t.Fatal(err)
			}
			writeFakeEnvelope(w, http.StatusOK, cert)
		default:
			writeFakeError(w, http.StatusNotFound, "Client certificate not found.")
		}
	})

	cert, err := GetClientCertificateByID(errorHandler, client, testClientCertificateID)
	requireNoError(t, err, diags.HasError())
	if cert == nil {
		t.Fatal("expected the client certificate")
	}
	if cert.ID != testClientCertificateID || cert.DisplayName != "prometheus-client" {
		t.Errorf("unexpected client certificate %#v", cert)
	}
	if cert.PublicKey == nil || !strings.Contains(*cert.PublicKey, "BEGIN CERTIFICATE") {
		t.Errorf("unexpected publicKey %v", cert.PublicKey)
	}
	if cert.AllowPrometheus == nil || !*cert.AllowPrometheus {
		t.Errorf("expected allowPrometheus true, got %v", cert.AllowPrometheus)
	}

	missing, err := GetClientCertificateByID(errorHandler, client, "00000000-0000-0000-0000-000000000000")
	if missing != nil || err != nil || diags.HasError() {
		t.Errorf("a client certificate that does not exist is not an error: %v, %v, %v", missing, err, diags.HasError())
	}
}

func TestGetClientCertificateByIDWithAnErrorOtherThanNotFound(t *testing.T) {
	grid, client, errorHandler, diags := newTestEnv(t)
	grid.handle("/api/v4/grid/client-certificates/", func(w http.ResponseWriter, r *http.Request) {
		writeFakeError(w, http.StatusForbidden, "Insufficient permissions.")
	})

	cert, err := GetClientCertificateByID(errorHandler, client, testClientCertificateID)
	if err == nil || cert != nil || !diags.HasError() {
		t.Fatalf("expected an error, got %v, %v", cert, err)
	}
}

func TestGetAllClientCertificatesFollowsThePages(t *testing.T) {
	grid, client, errorHandler, diags := newTestEnv(t)
	grid.handle("/api/v4/grid/client-certificates", listClientCertificates(manyClientCertificates(45)))

	all, err := GetAllClientCertificates(errorHandler, client, nil)
	requireNoError(t, err, diags.HasError())
	if len(all) != 45 {
		t.Fatalf("expected the 45 client certificates of the 3 pages, got %d", len(all))
	}
	names := make([]string, len(all))
	for index, cert := range all {
		names[index] = cert.DisplayName
	}
	sort.Strings(names)
	if names[0] != "cert-0" || names[44] != "cert-9" {
		t.Errorf("unexpected display names %v", names)
	}

	filtered, err := GetAllClientCertificates(errorHandler, client, &ClientCertificateDataSourceFilterModel{DisplayName: "cert-30"})
	requireNoError(t, err, diags.HasError())
	if len(filtered) != 1 || filtered[0].ID != "00000000-0000-0000-0000-000000000030" {
		t.Errorf("unexpected filtered client certificates %#v", filtered)
	}

	noMatch, err := GetAllClientCertificates(errorHandler, client, &ClientCertificateDataSourceFilterModel{DisplayName: "no-such-cert"})
	requireNoError(t, err, diags.HasError())
	if len(noMatch) != 0 {
		t.Errorf("expected no matching client certificates, got %#v", noMatch)
	}
}

func TestGetClientCertificateByDisplayName(t *testing.T) {
	certs := manyClientCertificates(45)
	// StorageGRID does not enforce unique display names: two certificates with the same name must report an error
	certs[40]["displayName"] = "twin"
	certs[41]["displayName"] = "twin"
	grid, client, errorHandler, diags := newTestEnv(t)
	grid.handle("/api/v4/grid/client-certificates", listClientCertificates(certs))

	cert, err := GetClientCertificateByDisplayName(errorHandler, client, "cert-44")
	requireNoError(t, err, diags.HasError())
	if cert == nil || cert.ID != "00000000-0000-0000-0000-000000000044" {
		t.Fatalf("expected the client certificate on the last page, got %#v", cert)
	}

	for name, expected := range map[string]string{"nope": "not found", "twin": "not unique"} {
		failures := len(diags.Errors())
		found, err := GetClientCertificateByDisplayName(errorHandler, client, name)
		if err == nil || found != nil || len(diags.Errors()) != failures+1 {
			t.Fatalf("%s: expected an error, got %v, %v", name, found, err)
		}
		if !strings.Contains(diags.Errors()[failures].Summary(), expected) {
			t.Errorf("%s: expected %q in %q", name, expected, diags.Errors()[failures].Summary())
		}
	}
}

func TestAnIDThatIsNotAClientCertificateIDIsNeverSent(t *testing.T) {
	for _, id := range []string{"", "../users/1", "123/../../config", "123?x=1", "123/extra", " 123", "123 "} {
		grid, client, errorHandler, diags := newTestEnv(t)
		grid.handle("/", func(w http.ResponseWriter, r *http.Request) {
			writeFakeEnvelope(w, http.StatusOK, map[string]interface{}{"id": testClientCertificateID, "displayName": "x"})
		})

		cert, err := GetClientCertificateByID(errorHandler, client, id)
		if cert != nil || err == nil {
			t.Errorf("%q: call must be refused", id)
		}
		if !diags.HasError() || !strings.Contains(diags.Errors()[0].Summary(), "invalid grid_client_certificate id") {
			t.Errorf("%q: the error must be reported to Terraform: %v", id, diags.Errors())
		}
		if calls := grid.summary(); len(calls) != 0 {
			t.Errorf("%q: nothing must be sent to StorageGRID, got %v", id, calls)
		}
	}
	if !IsClientCertificateID(testClientCertificateID) || !IsClientCertificateID("abc123") {
		t.Error("expected valid client certificate IDs to be accepted")
	}
}
