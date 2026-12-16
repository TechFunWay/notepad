package model

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"notepad/database"
)

// SecurityQuestionCount 是账号必须设置的安全问题组数。
const SecurityQuestionCount = 3

type SecurityQuestionInput struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type SecurityQuestion struct {
	Position   int
	Question   string
	AnswerHash string
}

// NormalizeSecurityQuestions 统一三组问题的输入格式，供注册和修改安全问题使用。
func NormalizeSecurityQuestions(inputs []SecurityQuestionInput) ([]SecurityQuestionInput, error) {
	if len(inputs) != SecurityQuestionCount {
		return nil, fmt.Errorf("请设置 %d 组安全问题", SecurityQuestionCount)
	}
	normalized := make([]SecurityQuestionInput, SecurityQuestionCount)
	seen := make(map[string]bool, SecurityQuestionCount)
	for i, in := range inputs {
		question := strings.TrimSpace(in.Question)
		answer := strings.TrimSpace(in.Answer)
		if question == "" || answer == "" {
			return nil, fmt.Errorf("请填写第 %d 组安全问题和答案", i+1)
		}
		if len([]rune(question)) > 200 {
			return nil, fmt.Errorf("第 %d 组安全问题不能超过 200 个字", i+1)
		}
		key := strings.ToLower(question)
		if seen[key] {
			return nil, errors.New("三组安全问题不能重复")
		}
		seen[key] = true
		normalized[i] = SecurityQuestionInput{Question: question, Answer: answer}
	}
	return normalized, nil
}

func normalizeSecurityAnswer(answer string) string {
	return strings.ToLower(strings.TrimSpace(answer))
}

// GetSecurityQuestions 按顺序返回用户已设置的安全问题（不返回答案哈希）。
func GetSecurityQuestions(userID int64) ([]SecurityQuestion, error) {
	rows, err := database.DB.Query(`SELECT position, question, answer_hash
		FROM user_security_questions
		WHERE user_id = ? AND TRIM(question) <> '' AND answer_hash <> ''
		ORDER BY position`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := make([]SecurityQuestion, 0, SecurityQuestionCount)
	for rows.Next() {
		var question SecurityQuestion
		if err := rows.Scan(&question.Position, &question.Question, &question.AnswerHash); err != nil {
			return nil, err
		}
		questions = append(questions, question)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(questions) > 0 {
		return questions, nil
	}

	// 兼容尚未运行 1.6.3 迁移的旧库 / 旧测试库：先读出 users 里的单组问题。
	var legacyQuestion, legacyAnswerHash string
	if err := database.DB.QueryRow(`SELECT COALESCE(security_question, ''), COALESCE(security_answer_hash, '')
		FROM users WHERE id = ?`, userID).Scan(&legacyQuestion, &legacyAnswerHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []SecurityQuestion{}, nil
		}
		return nil, err
	}
	legacyQuestion = strings.TrimSpace(legacyQuestion)
	if legacyQuestion == "" || legacyAnswerHash == "" {
		return []SecurityQuestion{}, nil
	}
	return []SecurityQuestion{{Position: 1, Question: legacyQuestion, AnswerHash: legacyAnswerHash}}, nil
}

// InsertSecurityQuestionsTx 在调用方事务中写入三组问题；入参应已通过 NormalizeSecurityQuestions。
func InsertSecurityQuestionsTx(tx *sql.Tx, userID int64, questions []SecurityQuestionInput) (string, string, error) {
	var firstQuestion, firstAnswerHash string
	for i, question := range questions {
		answerHash, err := bcrypt.GenerateFromPassword([]byte(normalizeSecurityAnswer(question.Answer)), bcrypt.DefaultCost)
		if err != nil {
			return "", "", err
		}
		if _, err := tx.Exec(`INSERT INTO user_security_questions (user_id, position, question, answer_hash)
			VALUES (?, ?, ?, ?)`, userID, i+1, question.Question, string(answerHash)); err != nil {
			return "", "", err
		}
		if i == 0 {
			firstQuestion = question.Question
			firstAnswerHash = string(answerHash)
		}
	}
	return firstQuestion, firstAnswerHash, nil
}

// ReplaceSecurityQuestions 在一个事务内替换三组问题，并同步 users 的旧单组字段。
func ReplaceSecurityQuestions(userID int64, inputs []SecurityQuestionInput) error {
	normalized, err := NormalizeSecurityQuestions(inputs)
	if err != nil {
		return err
	}
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM user_security_questions WHERE user_id = ?`, userID); err != nil {
		return err
	}
	firstQuestion, firstAnswerHash, err := InsertSecurityQuestionsTx(tx, userID, normalized)
	if err != nil {
		return err
	}
	result, err := tx.Exec(`UPDATE users SET security_question = ?, security_answer_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		firstQuestion, firstAnswerHash, userID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

// VerifySecurityAnswers 要求按用户已设置的问题顺序全部答对。
func VerifySecurityAnswers(userID int64, answers []string) (bool, error) {
	questions, err := GetSecurityQuestions(userID)
	if err != nil {
		return false, err
	}
	if len(questions) == 0 {
		return false, errors.New("未设置安全问题")
	}
	if len(answers) != len(questions) {
		return false, fmt.Errorf("请回答全部 %d 组安全问题", len(questions))
	}
	for i, question := range questions {
		if bcrypt.CompareHashAndPassword([]byte(question.AnswerHash), []byte(normalizeSecurityAnswer(answers[i]))) != nil {
			return false, nil
		}
	}
	return true, nil
}
