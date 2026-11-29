package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestGameContactRequiresOwnSessionAndDoesNotChangeLoginPhone(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	raw, _ := db.DB()
	raw.SetMaxOpenConns(1)
	t.Cleanup(func() { raw.Close() })
	require.NoError(t, db.Table("game_site_config").AutoMigrate(&h5BootstrapSiteRow{}))
	require.NoError(t, db.Table("game_country_configs").AutoMigrate(&h5BootstrapCountryRow{}))
	require.NoError(t, db.Table("game_site_config").Create(&h5BootstrapSiteRow{ID: 1, CountryCode: "ID", CurrencyCode: "IDR"}).Error)
	require.NoError(t, db.Table("game_country_configs").Create(&h5BootstrapCountryRow{CountryCode: "ID", CurrencyCode: "IDR", Status: true}).Error)
	for _, sql := range []string{
		`CREATE TABLE game_users(id INTEGER PRIMARY KEY,site_id INTEGER,status INTEGER,login_enabled INTEGER,email TEXT,phone TEXT,phone_country_code TEXT,updated_at DATETIME,deleted_at DATETIME)`,
		`INSERT INTO game_users VALUES(1,1,1,1,'','08123456789','+62',NULL,NULL),(2,1,1,1,'neighbor@example.test','8120000000','+62',NULL,NULL)`,
		`CREATE TABLE game_user_sessions(site_id INTEGER,user_id INTEGER,token_hash TEXT,expired_at DATETIME,revoked_at DATETIME,deleted_at DATETIME)`,
		`CREATE TABLE game_user_wallets(id INTEGER PRIMARY KEY,user_id INTEGER,site_id INTEGER,currency TEXT,cash_balance REAL,bonus_balance REAL,frozen_balance REAL,withdrawable_balance REAL,deleted_at DATETIME)`,
		`INSERT INTO game_user_wallets VALUES(1,1,1,'IDR',100,0,0,0,NULL)`,
		`CREATE TABLE game_register_reward_claims(id INTEGER PRIMARY KEY,user_id INTEGER,site_id INTEGER,status INTEGER,currency TEXT,updated_at DATETIME,deleted_at DATETIME)`,
	} {
		require.NoError(t, db.Exec(sql).Error)
	}
	require.NoError(t, db.Exec("INSERT INTO game_user_sessions(site_id,user_id,token_hash,expired_at) VALUES(1,1,?,?)", h5UserSessionHash("user_contact_fixture"), time.Now().Add(time.Hour)).Error)
	call := func(method, token, body string) map[string]any {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(method, "/profile/game-contact", strings.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		if token != "" {
			c.Request.Header.Set("Authorization", "Bearer "+token)
		}
		servePlayerContact(c, db, method == "PUT")
		require.Contains(t, w.Header().Get("Cache-Control"), "no-store")
		var result map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
		return result
	}
	for _, token := range []string{"", "user_invalid"} {
		require.EqualValues(t, 401, call("GET", token, "")["code"])
		require.EqualValues(t, 401, call("PUT", token, `{"email":"attacker@example.test"}`)["code"])
	}
	result := call("GET", "user_contact_fixture", "")
	require.EqualValues(t, 0, result["code"])
	require.Equal(t, "+628123456789", result["data"].(map[string]any)["phone"])
	require.EqualValues(t, 400, call("PUT", "user_contact_fixture", `{"email":"invalid"}`)["code"])
	result = call("PUT", "user_contact_fixture", `{"email":" member@example.test ","userID":2,"phone":"+62999999999"}`)
	require.EqualValues(t, 0, result["code"])
	var rows []struct {
		ID           uint64
		Email, Phone string
	}
	require.NoError(t, db.Table("game_users").Order("id").Find(&rows).Error)
	require.Equal(t, "member@example.test", rows[0].Email)
	require.Equal(t, "08123456789", rows[0].Phone)
	require.Equal(t, "neighbor@example.test", rows[1].Email)
}
