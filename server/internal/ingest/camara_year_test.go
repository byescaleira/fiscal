package ingest

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"liveresults/internal/publicdata"
	"liveresults/internal/sources/fetch"
)

type camaraFetcher struct {
	*fixtureFetcher
	dir     string
	missing string
	status  int
}

func (f *camaraFetcher) Cache(_ context.Context, raw string, _ int64) (fetch.Cached, error) {
	name := path.Base(raw)
	if f.missing != "" && strings.Contains(name, f.missing) {
		return fetch.Cached{}, &fetch.StatusError{URL: raw, Status: f.status}
	}
	data := filepath.Join("..", "sources", "camara", "testdata")
	if strings.HasPrefix(name, "Ano-") {
		out := filepath.Join(f.dir, name)
		return fetch.Cached{Path: out}, zipOf(filepath.Join(data, "ceap.csv"), out)
	}
	return fetch.Cached{Path: filepath.Join(data, strings.Split(name, "-")[0]+".csv")}, nil
}

func (f *camaraFetcher) JSONHeader(ctx context.Context, raw string, v any) (http.Header, error) {
	return nil, f.JSON(ctx, raw, v)
}

func zipOf(source, out string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	file, err := os.Create(out)
	if err != nil {
		return err
	}
	defer file.Close()
	z := zip.NewWriter(file)
	w, err := z.Create("ceap.csv")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(w, string(data)); err != nil {
		return err
	}
	return z.Close()
}

func camaraIngest(t *testing.T, now time.Time, years ...int) (*Ingest, *camaraFetcher) {
	t.Helper()
	dir := filepath.Join("..", "sources", "camara", "testdata")
	get := &camaraFetcher{dir: t.TempDir(), status: 404, fixtureFetcher: &fixtureFetcher{t: t, routes: map[string]string{
		"/deputados":        filepath.Join(dir, "deputados.json"),
		"/deputados/204379": filepath.Join(dir, "deputado.json"),
		"/historico":        filepath.Join(dir, "historico.json"),
		"/discursos":        filepath.Join(dir, "discursos.json"),
	}}}
	in := testIngest(t, Config{Years: years, UFs: []string{"ap"}, Workers: 1}, get, now)
	return in, get
}

var newYear = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func TestAYearTheChamberHasNotOpenedIsLeftOutInsteadOfBecomingZero(t *testing.T) {
	in, get := camaraIngest(t, newYear, 2026, 2027)
	get.missing = "2027"
	var rep Report
	res, err := in.loadCamara(context.Background(), &rep)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.people) == 0 {
		t.Fatal("no deputy was loaded")
	}
	for _, p := range res.people {
		if p.Activity[2026] == nil || p.Activity[2027] != nil {
			t.Errorf("%s: activity = %v", p.Name, p.Activity)
		}
	}
	if res.quotaTotal != nil {
		t.Errorf("quota of a year without a file = %d, want none", *res.quotaTotal)
	}
	if !strings.Contains(fmt.Sprint(rep), "2027") {
		t.Errorf("the year left out is not in the report: %+v", rep)
	}
}

func TestOnlyANotFoundOfTheCurrentYearIsLeftOut(t *testing.T) {
	for name, c := range map[string]struct {
		missing string
		status  int
	}{"closed year": {"2026", 404}, "source down": {"2027", 503}} {
		in, get := camaraIngest(t, newYear, 2026, 2027)
		get.missing, get.status = c.missing, c.status
		if _, err := in.loadCamara(context.Background(), &Report{}); err == nil {
			t.Errorf("%s: the load must fail and keep the last read", name)
		}
	}
	in, get := camaraIngest(t, newYear, 2027)
	get.missing = "2027"
	if _, err := in.loadCamara(context.Background(), &Report{}); err == nil {
		t.Error("a load without any open year must fail")
	}
}

func TestAYearAlreadyReadIsNotDroppedWhenItsFileDisappears(t *testing.T) {
	in, get := camaraIngest(t, newYear, 2026, 2027)
	db := expenseStore(t)
	in.UseStore(db)
	stored := []*publicdata.Person{{Name: "Pessoa A", HouseID: 1, Keys: []string{"camara:1"}, Activity: map[int]*publicdata.YearActivity{2027: {Year: 2027}}}}
	run, err := db.BeginRun(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.PutSourcePeople(context.Background(), run.ID, publicdata.HouseCamara, stored, true); err != nil {
		t.Fatal(err)
	}
	get.missing = "2027"
	if _, err := in.loadCamara(context.Background(), &Report{}); err == nil {
		t.Error("a year already in the store must not be left out")
	}
}
