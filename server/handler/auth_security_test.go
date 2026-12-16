package handler_test

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"notepad/auth"
	"notepad/database"
	"notepad/fnos"
	"notepad/router"
)

func md5hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func questionsPayload(prefix string) []map[string]string {
	return []map[string]string{
		{"question": prefix + "问题一？", "answer": md5hex(prefix + "答案一")},
		{"question": prefix + "问题二？", "answer": md5hex(prefix + "答案二")},
		{"question": prefix + "问题三？", "answer": md5hex(prefix + "答案三")},
	}
}

func doJSONRequest(t *testing.T, engine http.Handler, method, target string, body any, token string) (int, map[string]any) {
	t.Helper()
	var reader *strings.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = strings.NewReader(string(raw))
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, target, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	var payload map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec.Code, payload
}

func TestRegisterVerifyAndResetWithThreeSecurityQuestions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if err := database.Init(filepath.Join(t.TempDir(), "notepad.db"), "1.6.3"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.DB.Close() })
	auth.Init("security-test-secret")
	engine := router.Setup(t.TempDir(), t.TempDir(), fnos.Config{})

	// 缺少三组问题时不允许注册，避免新账号没有可用于找回密码的安全问题。
	code, payload := doJSONRequest(t, engine, http.MethodPost, "/api/auth/register", map[string]any{
		"username": "security-user", "password": md5hex("password123"),
	}, "")
	if code != http.StatusBadRequest {
		t.Fatalf("register without questions status = %d, body = %v", code, payload)
	}

	code, payload = doJSONRequest(t, engine, http.MethodPost, "/api/auth/register", map[string]any{
		"username": "security-user", "password": md5hex("password123"),
		"security_questions": questionsPayload("第一代"),
	}, "")
	if code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %v", code, payload)
	}
	token, _ := payload["token"].(string)
	if token == "" {
		t.Fatal("register response did not include a token")
	}

	code, payload = doJSONRequest(t, engine, http.MethodGet, "/api/auth/security-question?username=security-user", nil, "")
	if code != http.StatusOK {
		t.Fatalf("get questions status = %d, body = %v", code, payload)
	}
	names, _ := payload["security_questions"].([]any)
	if len(names) != 3 {
		t.Fatalf("expected 3 returned questions, got %v", payload)
	}
	if payload["security_question"] != names[0] {
		t.Fatalf("legacy first question field missing: %v", payload)
	}

	correctAnswers := []string{md5hex("第一代答案一"), md5hex("第一代答案二"), md5hex("第一代答案三")}
	code, payload = doJSONRequest(t, engine, http.MethodPost, "/api/auth/verify-answer", map[string]any{
		"username": "security-user", "security_answers": correctAnswers,
	}, "")
	if code != http.StatusOK {
		t.Fatalf("verify all answers status = %d, body = %v", code, payload)
	}
	code, _ = doJSONRequest(t, engine, http.MethodPost, "/api/auth/verify-answer", map[string]any{
		"username": "security-user", "security_answers": []string{correctAnswers[0], md5hex("错误"), correctAnswers[2]},
	}, "")
	if code != http.StatusBadRequest {
		t.Fatalf("verify wrong answer status = %d, want 400", code)
	}
	code, _ = doJSONRequest(t, engine, http.MethodPost, "/api/auth/verify-answer", map[string]any{
		"username": "security-user", "security_answers": correctAnswers[:1],
	}, "")
	if code != http.StatusBadRequest {
		t.Fatalf("verify only one of three answers status = %d, want 400", code)
	}

	code, payload = doJSONRequest(t, engine, http.MethodPut, "/api/auth/security-question", map[string]any{
		"security_questions": questionsPayload("第二代"),
	}, token)
	if code != http.StatusOK {
		t.Fatalf("update questions status = %d, body = %v", code, payload)
	}
	newAnswers := []string{md5hex("第二代答案一"), md5hex("第二代答案二"), md5hex("第二代答案三")}
	code, payload = doJSONRequest(t, engine, http.MethodPost, "/api/auth/forgot-password", map[string]any{
		"username": "security-user", "security_answers": newAnswers, "new_password": md5hex("newpassword123"),
	}, "")
	if code != http.StatusOK {
		t.Fatalf("forgot-password status = %d, body = %v", code, payload)
	}
	code, payload = doJSONRequest(t, engine, http.MethodPost, "/api/auth/login", map[string]any{
		"username": "security-user", "password": md5hex("newpassword123"),
	}, "")
	if code != http.StatusOK {
		t.Fatalf("login after reset status = %d, body = %v", code, payload)
	}

	// 只提交两组的新设置必须被拒绝，不能覆盖已设置的三组问题。
	code, _ = doJSONRequest(t, engine, http.MethodPut, "/api/auth/security-question", map[string]any{
		"security_questions": questionsPayload("第坏组")[:2],
	}, token)
	if code != http.StatusBadRequest {
		t.Fatalf("update with two questions status = %d, want 400", code)
	}

	// 旧版客户端只提交单个 security_answer 时，只要该账号只有一组问题仍可验证。
	legacyPasswordHash, _ := bcryptHashForTest("pass123456")
	legacyAnswerHash, _ := bcryptHashForTest(md5hex("旧答案"))
	result, err := database.DB.Exec(`INSERT INTO users (username, password_hash, security_question, security_answer_hash, role) VALUES (?, ?, ?, ?, 'user')`,
		"legacy-user", legacyPasswordHash, "旧问题？", legacyAnswerHash)
	if err != nil {
		t.Fatal(err)
	}
	_ = result
	code, payload = doJSONRequest(t, engine, http.MethodPost, "/api/auth/verify-answer", map[string]any{
		"username": "legacy-user", "security_answer": md5hex("旧答案"),
	}, "")
	if code != http.StatusOK {
		t.Fatalf("legacy single answer verify status = %d, body = %v", code, payload)
	}
}

func bcryptHashForTest(value string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.MinCost)
	return string(hash), err
}
