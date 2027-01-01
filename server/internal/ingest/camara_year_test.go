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
	if _, ok := res.quota[2027]; ok || res.quota.latest() != 2026 {
		t.Errorf("quota = %v, want 2026 and nothing of 2027", res.quota)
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

func bothHouses(t *testing.T, now time.Time) (*Ingest, *camaraFetcher) {
	t.Helper()
	in, get := camaraIngest(t, now, 2026, 2027)
	for k, v := range senadoFixtures(t).routes {
		get.routes[k] = v
	}
	get.routes["/despesas_ceaps/2027"] = ""
	in.cfg.UFs = []string{"ac", "ap"}
	in.cfg.Sources = map[string]bool{"camara": true, "senado": true}
	return in, get
}

type publishedQuota struct {
	Year  int `json:"year"`
	Quota struct {
		Deputies *int64 `json:"federalDeputiesCents"`
		Senators *int64 `json:"senatorsCents"`
	} `json:"quota"`
}

func TestTheAllowanceOfTheLastOpenYearIsPublishedWithItsOwnYear(t *testing.T) {
	in, get := bothHouses(t, newYear)
	get.missing = "2027"
	if _, err := in.Full(context.Background()); err != nil {
		t.Fatal(err)
	}
	var q publishedQuota
	readJSON(t, filepath.Join(in.cfg.PublicDir, "v1", "money", "overview.json"), &q)
	if q.Year != 2026 || q.Quota.Deputies == nil || q.Quota.Senators == nil || *q.Quota.Deputies == 0 || *q.Quota.Senators == 0 {
		t.Fatalf("overview = %+v", q)
	}
}

func TestAHouseReadFromTheStoreKeepsTheYearOfItsAllowance(t *testing.T) {
	in, get := bothHouses(t, time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC))
	in.cfg.Years = []int{2026}
	in.UseStore(expenseStore(t))
	if _, err := in.Full(context.Background()); err != nil {
		t.Fatal(err)
	}
	get.missing = "2027"
	in.now = func() time.Time { return newYear }
	in.cfg.Years = []int{2026, 2027}
	in.cfg.Refresh = map[string]bool{"senado": true}
	if _, err := in.Full(context.Background()); err != nil {
		t.Fatal(err)
	}
	var q publishedQuota
	readJSON(t, filepath.Join(in.cfg.PublicDir, "v1", "money", "overview.json"), &q)
	if q.Year != 2026 || q.Quota.Deputies == nil || *q.Quota.Deputies == 0 {
		t.Fatalf("overview = %+v", q)
	}
}

func TestAVoteOfAYearLeftOutStaysInTheStoreAndOnTheSite(t *testing.T) {
	in, get := bothHouses(t, time.Date(2027, 2, 3, 12, 0, 0, 0, time.UTC))
	db := expenseStore(t)
	in.UseStore(db)
	ctx := context.Background()
	run, err := db.BeginRun(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	vote := &publicdata.HouseVote{ID: "camara-hot1", House: publicdata.HouseCamara, Date: "2027-02-02", Time: "18:00", Description: "Texto-base", Ballots: []publicdata.Ballot{{PersonKey: "camara:204379", UF: "AP", Vote: "yes"}}}
	if _, err := db.PutVotes(ctx, run.ID, publicdata.HouseCamara, []*publicdata.HouseVote{vote}, false); err != nil {
		t.Fatal(err)
	}
	get.missing = "eventosPresencaDeputados-2027"
	for range 2 {
		if _, err := in.Full(ctx); err != nil {
			t.Fatal(err)
		}
	}
	votes, err := db.Votes(ctx, publicdata.HouseCamara)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, v := range votes {
		if v.ID == vote.ID {
			found += len(v.Ballots)
		}
	}
	if found != 1 {
		t.Errorf("ballots of the vote in the store = %d, want 1", found)
	}
	if _, err := os.Stat(filepath.Join(in.cfg.PublicDir, "v1", "votes", "camara-hot1.json")); err != nil {
		t.Errorf("the vote left the site: %v", err)
	}
}

func TestTheAllowanceYearIsTheLastOneBothHousesHave(t *testing.T) {
	year := func(total int64) quotaYear {
		return quotaYear{Total: total, ByCategory: map[string]int64{"Telefonia": total}}
	}
	legacy := int64(7)
	for name, c := range map[string]struct {
		deputies, senators houseQuota
		year               int
		total              int64
	}{
		"both open":              {houseQuota{2026: year(1), 2027: year(2)}, houseQuota{2026: year(3), 2027: year(4)}, 2027, 6},
		"senate without 2027":    {houseQuota{2026: year(1), 2027: year(2)}, houseQuota{2026: year(3)}, 2026, 4},
		"chamber without 2027":   {houseQuota{2026: year(1)}, houseQuota{2026: year(3), 2027: year(4)}, 2026, 4},
		"only one house":         {houseQuota{2026: year(1)}, nil, 2026, 1},
		"stored before the year": {quotaSnapshot{Year: 2026, Total: &legacy, ByCategory: map[string]int64{"Telefonia": 7}}.quota(), houseQuota{2026: year(3), 2027: year(4)}, 2026, 10},
		"stored with two years":  {quotaSnapshot{Year: 2027, Total: &legacy, Years: houseQuota{2026: year(5), 2027: year(7)}}.quota(), houseQuota{2026: year(3)}, 2026, 8},
		"nothing":                {nil, nil, 2027, 0},
	} {
		got := quotaTotals(2027, c.deputies, c.senators)
		if got.Year != c.year || got.ByCategory["Telefonia"] != c.total {
			t.Errorf("%s: %+v, want %d in %d", name, got, c.total, c.year)
		}
	}
}
