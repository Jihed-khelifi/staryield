package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const testSchema = `{"attributes":[{"name":"FIRSTNAME","category":"normal","type":"text"},{"name":"LIFE_PATH","category":"normal","type":"float"},{"name":"LIFE_PATH_CHALLENGE","category":"normal","type":"text"}]}`

func TestReconcile(t *testing.T) {
	for _, apply := range []bool{false, true} {
		t.Run(fmt.Sprint(apply), func(t *testing.T) {
			var writes []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("api-key") != "test" {
					t.Error("missing key")
				}
				if r.Method == "POST" {
					writes = append(writes, r.URL.Path)
				}
				switch r.URL.Path {
				case "/contacts/attributes":
					fmt.Fprint(w, testSchema)
				case "/contacts/lists/4/contacts":
					if r.URL.Query().Get("offset") == "0" {
						fmt.Fprint(w, `{"count":2,"contacts":[{"email":"old@example.org"}]}`)
					} else {
						fmt.Fprint(w, `{"count":2,"contacts":[{"email":"blocked@example.org","emailBlacklisted":true}]}`)
					}
				case "/contacts/lists/4/contacts/remove":
					var body struct{ Emails []string }
					if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Emails) != 1 || body.Emails[0] != "old@example.org" {
						t.Error("wrong removal")
					}
					fmt.Fprint(w, `{"contacts":{"success":["old@example.org"]}}`)
				case "/contacts/left@example.org":
					fmt.Fprint(w, `{"listUnsubscribed":[4]}`)
				case "/contacts/new@example.org":
					w.WriteHeader(404)
				case "/contacts":
					var data map[string]any
					if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
						t.Error(err)
						return
					}
					if len(data) != 4 || data["email"] != "new@example.org" || fmt.Sprint(data["listIds"]) != "[4]" || fmt.Sprint(data["attributes"]) != "map[FIRSTNAME:Jo LIFE_PATH:<nil> LIFE_PATH_CHALLENGE:]" || data["updateEnabled"] != true {
						t.Errorf("unexpected data: %v", data)
					}
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(500)
				}
			}))
			defer server.Close()
			c := client{server.URL, "test", 4, server.Client()}
			want := map[string]profile{"new@example.org": {DisplayName: "Jo Smith"}, "blocked@example.org": {}, "left@example.org": {}}
			if err := c.sync(context.Background(), want, apply); err != nil {
				t.Fatal(err)
			}
			if (!apply && len(writes) != 0) || (apply && fmt.Sprint(writes) != "[/contacts/lists/4/contacts/remove /contacts]") {
				t.Fatal(writes)
			}
		})
	}
}

func TestStopOnFailedRemoval(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/contacts/attributes":
			fmt.Fprint(w, testSchema)
		case "/contacts/lists/4/contacts":
			fmt.Fprint(w, `{"count":1,"contacts":[{"email":"old@example.org"}]}`)
		case "/contacts/lists/4/contacts/remove":
			fmt.Fprint(w, `{"contacts":{"failure":["old@example.org"]}}`)
		default:
			t.Error("continued after failure")
		}
	}))
	defer server.Close()
	c := client{server.URL, "test", 4, server.Client()}
	if err := c.sync(context.Background(), map[string]profile{"new@example.org": {}}, true); err == nil {
		t.Fatal("failed removal ignored")
	}
}

func TestWelcomeAttributes(t *testing.T) {
	d := time.Date(1990, 11, 29, 0, 0, 0, 0, time.UTC)
	a := profile{DisplayName: " Jo Smith ", BirthDate: &d}.attributes()
	if len(a) != 3 || a["FIRSTNAME"] != "Jo" || a["LIFE_PATH"] != 5 || a["LIFE_PATH_CHALLENGE"] == "" {
		t.Fatal(a)
	}
	for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 22, 33} {
		if challenges[n] == "" {
			t.Fatal(n)
		}
	}
}
