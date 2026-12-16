package fnos

import (
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"notepad/auth"
	"notepad/database"
	"notepad/model"
)

func setupTestDB(t *testing.T) {
	t.Helper()
	if err := database.Init(filepath.Join(t.TempDir(), "notepad.db"), "1.6.3"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.DB.Close() })
	auth.Init("test-secret")
}

func testSecurityQuestions() []model.SecurityQuestionInput {
	return []model.SecurityQuestionInput{
		{Question: "第一所学校？", Answer: "a1"},
		{Question: "第一只宠物？", Answer: "a2"},
		{Question: "出生城市？", Answer: "a3"},
	}
}

func TestIdentityRequiresGatewayConnection(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/api/auth/fnos/login", nil)
	c.Request.Header.Set("X-Trim-Userid", "1001")
	c.Request.Header.Set("X-Trim-Username", "spoofed")
	if _, ok := IdentityFromRequest(c); ok {
		t.Fatal("TCP request must not be trusted from headers alone")
	}
}

func TestRegisterBindAndLogin(t *testing.T) {
	setupTestDB(t)
	identity := Identity{UserID: 1001, Username: "nas-user"}
	user, token, err := Bind(identity, "register", "admin", "hashed-client-password", testSecurityQuestions())
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != "admin" || token == "" {
		t.Fatalf("unexpected registration result: %#v token=%q", user, token)
	}
	if qs, err := model.GetSecurityQuestions(user.ID); err != nil || len(qs) != 3 {
		t.Fatalf("fnOS bind register should store 3 questions: %#v err=%v", qs, err)
	}
	loggedIn, loginToken, err := Login(identity)
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.ID != user.ID || loginToken == "" {
		t.Fatalf("unexpected login result: %#v token=%q", loggedIn, loginToken)
	}
}

func TestNASRegisterCreatesFirstAdmin(t *testing.T) {
	setupTestDB(t)
	identity := Identity{UserID: 1002, Username: "nas-admin"}
	user, token, err := Bind(identity, "nas_register", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != identity.Username || user.Role != "admin" || token == "" {
		t.Fatalf("unexpected NAS registration result: %#v token=%q", user, token)
	}
	if _, _, err := Login(identity); err != nil {
		t.Fatal(err)
	}
}
