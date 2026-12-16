package model

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"notepad/database"
)

func initSecurityTestDB(t *testing.T, version string) {
	t.Helper()
	if err := database.Init(filepath.Join(t.TempDir(), "notepad.db"), version); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if database.DB != nil {
			_ = database.DB.Close()
		}
	})
}

func testQuestionSet() []SecurityQuestionInput {
	return []SecurityQuestionInput{
		{Question: "第一所学校的名称？", Answer: "answer-one"},
		{Question: "第一只宠物的名字？", Answer: "answer-two"},
		{Question: "出生的城市？", Answer: "answer-three"},
	}
}

func TestNormalizeSecurityQuestions(t *testing.T) {
	if _, err := NormalizeSecurityQuestions(testQuestionSet()[:2]); err == nil {
		t.Fatal("expected an error for fewer than three questions")
	}
	if _, err := NormalizeSecurityQuestions(testQuestionSet()); err != nil {
		t.Fatalf("valid questions rejected: %v", err)
	}
	duplicate := testQuestionSet()
	duplicate[1].Question = " 第一所学校的名称？ "
	if _, err := NormalizeSecurityQuestions(duplicate); err == nil || !strings.Contains(err.Error(), "不能重复") {
		t.Fatalf("expected duplicate-question error, got %v", err)
	}
	missingAnswer := testQuestionSet()
	missingAnswer[2].Answer = "   "
	if _, err := NormalizeSecurityQuestions(missingAnswer); err == nil || !strings.Contains(err.Error(), "第 3 组") {
		t.Fatalf("expected missing answer error, got %v", err)
	}
}

func TestCreateUserWithThreeSecurityQuestions(t *testing.T) {
	initSecurityTestDB(t, "1.6.3")
	user, err := CreateUserWithQuestions("alice", "password", testQuestionSet(), "")
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != "admin" {
		t.Fatalf("first user role = %q, want admin", user.Role)
	}
	questions, err := GetSecurityQuestions(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(questions) != 3 || questions[0].Question != "第一所学校的名称？" || questions[2].Question != "出生的城市？" {
		t.Fatalf("unexpected stored questions: %#v", questions)
	}
	if ok, err := VerifySecurityAnswers(user.ID, []string{"answer-one", "ANSWER-TWO ", "answer-three"}); err != nil || !ok {
		t.Fatalf("all answers should verify: ok=%v err=%v", ok, err)
	}
	if ok, err := VerifySecurityAnswers(user.ID, []string{"answer-one", "wrong", "answer-three"}); err != nil || ok {
		t.Fatalf("one wrong answer must fail: ok=%v err=%v", ok, err)
	}
	if _, err := VerifySecurityAnswers(user.ID, []string{"answer-one"}); err == nil {
		t.Fatal("expected an error when only one of three answers is supplied")
	}

	replacement := []SecurityQuestionInput{
		{Question: "新问题一？", Answer: "new-one"},
		{Question: "新问题二？", Answer: "new-two"},
		{Question: "新问题三？", Answer: "new-three"},
	}
	if err := ReplaceSecurityQuestions(user.ID, replacement); err != nil {
		t.Fatal(err)
	}
	if ok, err := VerifySecurityAnswers(user.ID, []string{"answer-one", "answer-two", "answer-three"}); err != nil || ok {
		t.Fatalf("old answers must no longer verify: ok=%v err=%v", ok, err)
	}
	if ok, err := VerifySecurityAnswers(user.ID, []string{"new-one", "new-two", "new-three"}); err != nil || !ok {
		t.Fatalf("new answers should verify: ok=%v err=%v", ok, err)
	}
	var legacyQ string
	if err := database.DB.QueryRow("SELECT security_question FROM users WHERE id = ?", user.ID).Scan(&legacyQ); err != nil {
		t.Fatal(err)
	}
	if legacyQ != "新问题一？" {
		t.Fatalf("legacy first question was not synced: %q", legacyQ)
	}
}

func TestUpgradeV163CopiesLegacySecurityQuestion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notepad.db")
	if err := database.Init(path, "1.6.2"); err != nil {
		t.Fatal(err)
	}
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	answerHash, _ := bcrypt.GenerateFromPassword([]byte("legacy-answer"), bcrypt.MinCost)
	result, err := database.DB.Exec(`INSERT INTO users (username, password_hash, security_question, security_answer_hash, role) VALUES (?, ?, ?, ?, 'admin')`,
		"legacy-user", string(passwordHash), "旧问题？", string(answerHash))
	if err != nil {
		t.Fatal(err)
	}
	legacyID, _ := result.LastInsertId()
	if err := database.DB.Close(); err != nil {
		t.Fatal(err)
	}
	if err := database.Init(path, "1.6.3"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.DB.Close() })

	questions, err := GetSecurityQuestions(legacyID)
	if err != nil {
		t.Fatal(err)
	}
	if len(questions) != 1 || questions[0].Question != "旧问题？" {
		t.Fatalf("legacy question was not migrated: %#v", questions)
	}
	if ok, err := VerifySecurityAnswers(legacyID, []string{"legacy-answer"}); err != nil || !ok {
		t.Fatalf("legacy answer should verify: ok=%v err=%v", ok, err)
	}
	if err := ReplaceSecurityQuestions(legacyID, testQuestionSet()); err != nil {
		t.Fatal(err)
	}
	if ok, err := VerifySecurityAnswers(legacyID, []string{"answer-one", "answer-two", "answer-three"}); err != nil || !ok {
		t.Fatalf("replacement answers should verify: ok=%v err=%v", ok, err)
	}
}
