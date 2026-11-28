package storage

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNeonConnectionString(t *testing.T) {
	config, err := pgxpool.ParseConfig("postgresql://user:example@host.example/pingo?sslmode=require&channel_binding=require")
	if err != nil {
		t.Fatal(err)
	}
	if config.ConnConfig.ChannelBinding != "require" {
		t.Fatalf("channel binding = %q", config.ConnConfig.ChannelBinding)
	}
}

func TestNumericIDRejectsNonCanonicalValues(t *testing.T) {
	for _, id := range []string{"user_0", "user_01", "user_-1", "user_1x", "sub_1"} {
		if _, ok := numericID(id, "user_"); ok {
			t.Errorf("accepted %q", id)
		}
	}
	if number, ok := numericID("user_17", "user_"); !ok || number != 17 {
		t.Errorf("got %d, %v", number, ok)
	}
}
