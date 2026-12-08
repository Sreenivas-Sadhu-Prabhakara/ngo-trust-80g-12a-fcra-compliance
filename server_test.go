package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sreenivas-sadhu-prabhakara/ngo-trust-80g-12a-fcra-compliance/internal/ngo"
)

func newTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ngo-data.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	ui := fstest.MapFS{"index.html": {Data: []byte("<title>ui</title>")}}
	srv := httptest.NewServer(NewServer(store, ui))
	t.Cleanup(srv.Close)
	return srv, path
}

func call(t *testing.T, srv *httptest.Server, method, path, contentType, body string, out any) int {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if out != nil {
		if s, ok := out.(*string); ok {
			*s = string(raw)
		} else if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("%s %s: %v\n%s", method, path, err, raw)
		}
	}
	return resp.StatusCode
}

const js = "application/json"

func TestEndToEndDonorsTo10BDAnd10BE(t *testing.T) {
	srv, path := newTestServer(t)

	var entity struct{ ID string }
	if code := call(t, srv, "PUT", "/api/entity", js, `{"name":"Asha Seva Trust","pan":"AAATA1234Q",
		"reg12AB":{"number":"U1","validFrom":"2022-04-01","validTo":"2027-03-31"},
		"reg80G":{"number":"AAATA1234QF20221","validFrom":"2022-04-01","validTo":"2027-03-31"}}`, &entity); code != 200 || entity.ID == "" {
		t.Fatalf("create entity: %d", code)
	}
	q := "?entity=" + entity.ID

	var imported struct{ Added, NewDonors int }
	csv := "date,donor name,donor address,id code,id number,amount,section,type,mode,receipt,foreign\n" +
		"2025-06-01,Ravi Kumar,Mysuru,1,ABCPK1234L,5000,80G,others,electronic,R1,\n" +
		"2025-07-01,Ravi Kumar,Mysuru,1,ABCPK1234L,2500,80G,others,electronic,R2,\n" +
		"2025-08-01,Meera Rao,Bengaluru,2,123456789012,1500,80G,corpus,cash,R3,\n"
	if code := call(t, srv, "POST", "/api/donations.csv"+q, "text/csv", csv, &imported); code != 200 || imported.Added != 3 || imported.NewDonors != 2 {
		t.Fatalf("import: %d %+v", code, imported)
	}

	var st struct {
		Rows   []struct{ Amount int64 }
		Total  int64
		Errors int
	}
	if code := call(t, srv, "GET", "/api/10bd"+q+"&fy=2025-26&asOf=2026-05-01", "", "", &st); code != 200 || len(st.Rows) != 2 || st.Total != 900000 || st.Errors != 0 {
		t.Fatalf("10bd: %d %+v", code, st)
	}
	var file string
	if code := call(t, srv, "GET", "/api/10bd.csv"+q+"&fy=2025-26", "", "", &file); code != 200 || !strings.Contains(file, "Ravi Kumar,Mysuru,Others") || !strings.Contains(file, ",7500\n") {
		t.Fatalf("csv: %d\n%s", code, file)
	}

	var set struct {
		Ready        bool
		Certificates []struct{ ARN string }
	}
	call(t, srv, "GET", "/api/10be"+q+"&fy=2025-26", "", "", &set)
	if set.Ready {
		t.Fatal("certificates are not ready before 10BD is recorded as filed")
	}
	if code := call(t, srv, "PUT", "/api/filing"+q, js, `{"key":"10bd|FY 2025-26","filedOn":"2026-05-10","ack":"ARN-1"}`, nil); code != 200 {
		t.Fatalf("filing: %d", code)
	}
	call(t, srv, "GET", "/api/10be"+q+"&fy=2025-26", "", "", &set)
	if !set.Ready || len(set.Certificates) != 2 || set.Certificates[0].ARN != "ARN-1" {
		t.Fatalf("10be: %+v", set)
	}

	var cal struct {
		Items []struct{ Key, Status string }
	}
	call(t, srv, "GET", "/api/calendar"+q+"&asOf=2026-05-20&from=2026-04-01&to=2026-06-30", "", "", &cal)
	var found bool
	for _, it := range cal.Items {
		if it.Key == "10bd|FY 2025-26" {
			found = it.Status == "filed"
		}
	}
	if !found {
		t.Fatalf("calendar shows 10BD filed: %+v", cal)
	}

	// Everything is on disk, owner-only.
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("data file: %v %v", err, info)
	}
	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened.Read(func(reg *ngo.Register) {
		if len(reg.Entities) != 1 || len(reg.Entities[0].Donations) != 3 {
			t.Errorf("reload: %+v", reg.Entities)
		}
	})
}

func TestRejections(t *testing.T) {
	srv, _ := newTestServer(t)
	if code := call(t, srv, "PUT", "/api/entity", "text/plain", `{"name":"X"}`, nil); code != http.StatusUnsupportedMediaType {
		t.Errorf("a write without a JSON content type is refused: %d", code)
	}
	if code := call(t, srv, "PUT", "/api/entity", js, `{"name":"X","pan":"BAD"}`, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("bad PAN: %d", code)
	}
	if code := call(t, srv, "GET", "/api/calendar?entity=nope", "", "", nil); code != http.StatusNotFound {
		t.Errorf("unknown entity: %d", code)
	}
	if code := call(t, srv, "PUT", "/api/params", js, `{"fcraAdminCapPercent":0}`, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("invalid params: %d", code)
	}

	var entity struct{ ID string }
	call(t, srv, "PUT", "/api/entity", js, `{"name":"Y"}`, &entity)
	q := "?entity=" + entity.ID
	var donor struct{ ID string }
	call(t, srv, "PUT", "/api/donor"+q, js, `{"name":"No ID"}`, &donor)
	call(t, srv, "PUT", "/api/donation"+q, js, `{"donorId":"`+donor.ID+`","date":"2025-05-01","amount":10000,"type":"Others","mode":"Cash"}`, nil)
	var errBody struct{ Error string }
	if code := call(t, srv, "GET", "/api/10bd.csv"+q+"&fy=2025-26", "", "", &errBody); code != http.StatusUnprocessableEntity || !strings.Contains(errBody.Error, "error") {
		t.Errorf("a statement with errors produces no file: %d %+v", code, errBody)
	}
	if code := call(t, srv, "DELETE", "/api/donor"+q+"&id="+donor.ID, "", "", nil); code != http.StatusUnprocessableEntity {
		t.Errorf("donor with donations: %d", code)
	}
	if code := call(t, srv, "GET", "/", "", "", nil); code != 200 {
		t.Errorf("ui: %d", code)
	}
}
