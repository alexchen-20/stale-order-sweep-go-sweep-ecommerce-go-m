package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type Order struct {
	ID, State string
	UpdatedAt time.Time
}

func stale(o Order, now time.Time, age time.Duration) bool {
	return (o.State == "checkout" || o.State == "fulfillment") && now.Sub(o.UpdatedAt) >= age
}

type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error json.RawMessage `json:"error"`
}
type InfraiClient struct {
	base, key string
	http      *http.Client
}

func (c InfraiClient) call(method, path string, body, out any, idem string) error {
	var raw []byte
	var err error
	if body != nil {
		raw, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, e := http.NewRequest(method, c.base+path, bytes.NewReader(raw))
		if e != nil {
			return e
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}
		res, e := c.http.Do(req)
		if e != nil {
			return e
		}
		var env envelope
		e = json.NewDecoder(res.Body).Decode(&env)
		res.Body.Close()
		if e != nil {
			return e
		}
		if res.StatusCode == http.StatusTooManyRequests {
			d := time.Duration(1<<attempt) * 100 * time.Millisecond
			if v := res.Header.Get("Retry-After"); v != "" {
				if n, e := time.ParseDuration(v + "s"); e == nil {
					d = n
				}
			}
			time.Sleep(d)
			continue
		}
		if !env.OK {
			return fmt.Errorf("infrai request rejected: %s", env.Error)
		}
		if out != nil {
			return json.Unmarshal(env.Data, out)
		}
		return nil
	}
	return errors.New("retry limit reached")
}
func schedule(c InfraiClient, task string) (string, error) {
	var d struct {
		JobID string `json:"job_id"`
	}
	err := c.call("POST", "/v1/cron/create", map[string]string{"cron_expr": "*/15 * * * *", "task": task}, &d, "stale-sweep-cron")
	return d.JobID, err
}
func publish(c InfraiClient, payload string) error {
	return c.call("POST", "/v1/queue/publish", map[string]string{"queue": "stale-order-cleanup", "payload": payload}, nil, "sweep-"+payload)
}
func runSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	orders := []Order{{"o-17", "checkout", time.Now().Add(-2 * time.Hour)}, {"o-18", "shipped", time.Now().Add(-3 * time.Hour)}}
	count := 0
	for _, o := range orders {
		if stale(o, time.Now(), time.Hour) {
			count++
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"stale_orders": count})
}
func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if strings.TrimSpace(key) == "" {
		panic("INFRAI_API_KEY is required")
	}
	c := InfraiClient{"https://api.infrai.cc", key, &http.Client{Timeout: 20 * time.Second}}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	task := "http://localhost:" + port + "/internal/cleanup"
	if id, err := schedule(c, task); err != nil {
		panic(err)
	} else {
		fmt.Println("scheduled job:", id)
	}
	http.HandleFunc("/internal/cleanup", runSweep)
	panic(http.ListenAndServe(":"+port, nil))
}
