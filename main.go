package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Problem struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	InputFormat string    `json:"input_format"`
	OutputFormat string   `json:"output_format"`
	SampleInput string    `json:"sample_input"`
	SampleOutput string   `json:"sample_output"`
	TimeLimit   int       `json:"time_limit"`
	MemoryLimit int       `json:"memory_limit"`
	CreatedAt   time.Time `json:"created_at"`
}

type TestCase struct {
	ID             int    `json:"id"`
	ProblemID      int    `json:"problem_id"`
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
}

type Submission struct {
	ID          int       `json:"id"`
	ProblemID   int       `json:"problem_id"`
	ProblemTitle string    `json:"problem_title"`
	Code        string    `json:"code"`
	Status      string    `json:"status"`
	TimeUsed    int       `json:"time_used"`
	MemoryUsed  int       `json:"memory_used"`
	SubmittedAt time.Time `json:"submitted_at"`
	JudgeCases  []JudgeCase `json:"judge_cases,omitempty"`
}

type JudgeCase struct {
	ID           int    `json:"id"`
	SubmissionID int    `json:"submission_id"`
	CaseID       int    `json:"case_id"`
	Status       string `json:"status"`
	ActualOutput string `json:"actual_output"`
}

type Ranking struct {
	ACCount     int `json:"ac_count"`
	SubmitCount int `json:"submit_count"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./oj.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/problems", problemsHandler)
	http.HandleFunc("/api/problems/", problemHandler)
	http.HandleFunc("/api/submit", submitHandler)
	http.HandleFunc("/api/submissions", submissionsHandler)
	http.HandleFunc("/api/ranking", rankingHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func initDB() {
	sqlStmt := `
	CREATE TABLE IF NOT EXISTS problems (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		input_format TEXT NOT NULL,
		output_format TEXT NOT NULL,
		sample_input TEXT NOT NULL,
		sample_output TEXT NOT NULL,
		time_limit INTEGER NOT NULL DEFAULT 1,
		memory_limit INTEGER NOT NULL DEFAULT 128,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS test_cases (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		input TEXT NOT NULL,
		expected_output TEXT NOT NULL,
		FOREIGN KEY (problem_id) REFERENCES problems(id)
	);
	CREATE TABLE IF NOT EXISTS submissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		problem_id INTEGER NOT NULL,
		code TEXT NOT NULL,
		status TEXT NOT NULL,
		time_used INTEGER DEFAULT 0,
		memory_used INTEGER DEFAULT 0,
		submitted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (problem_id) REFERENCES problems(id)
	);
	CREATE TABLE IF NOT EXISTS judge_cases (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		submission_id INTEGER NOT NULL,
		case_id INTEGER NOT NULL,
		status TEXT NOT NULL,
		actual_output TEXT NOT NULL,
		FOREIGN KEY (submission_id) REFERENCES submissions(id)
	);
	`
	_, err := db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		return
	}

	initSampleData()
}

func initSampleData() {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM problems").Scan(&count)
	if count > 0 {
		return
	}

	problems := []Problem{
		{
			Title:        "A + B Problem",
			Description:  "Calculate a + b",
			InputFormat:  "Two integers a and b",
			OutputFormat: "The sum of a and b",
			SampleInput:  "1 2",
			SampleOutput: "3",
			TimeLimit:    1,
			MemoryLimit:  128,
		},
		{
			Title:        "Hello World",
			Description:  "Print 'Hello, World!'",
			InputFormat:  "No input",
			OutputFormat: "Hello, World!",
			SampleInput:  "",
			SampleOutput: "Hello, World!",
			TimeLimit:    1,
			MemoryLimit:  128,
		},
		{
			Title:        "Sum of Array",
			Description:  "Calculate the sum of an array",
			InputFormat:  "First line: n, second line: n integers",
			OutputFormat: "The sum of the array",
			SampleInput:  "3\n1 2 3",
			SampleOutput: "6",
			TimeLimit:    1,
			MemoryLimit:  128,
		},
	}

	testCases := [][]TestCase{
		{
			{Input: "1 2", ExpectedOutput: "3"},
			{Input: "100 200", ExpectedOutput: "300"},
			{Input: "-1 1", ExpectedOutput: "0"},
		},
		{
			{Input: "", ExpectedOutput: "Hello, World!"},
		},
		{
			{Input: "3\n1 2 3", ExpectedOutput: "6"},
			{Input: "5\n1 1 1 1 1", ExpectedOutput: "5"},
		},
	}

	for i, p := range problems {
		res, _ := db.Exec(`
			INSERT INTO problems (title, description, input_format, output_format, sample_input, sample_output, time_limit, memory_limit)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, p.Title, p.Description, p.InputFormat, p.OutputFormat, p.SampleInput, p.SampleOutput, p.TimeLimit, p.MemoryLimit)
		pid, _ := res.LastInsertId()
		for _, tc := range testCases[i] {
			db.Exec(`
				INSERT INTO test_cases (problem_id, input, expected_output)
				VALUES (?, ?, ?)
			`, pid, tc.Input, tc.ExpectedOutput)
		}
	}
}

func getProblems() ([]Problem, error) {
	rows, err := db.Query("SELECT id, title, time_limit, memory_limit, created_at FROM problems ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var problems []Problem
	for rows.Next() {
		var p Problem
		err := rows.Scan(&p.ID, &p.Title, &p.TimeLimit, &p.MemoryLimit, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		problems = append(problems, p)
	}
	return problems, nil
}

func getProblem(id int) (*Problem, error) {
	var p Problem
	err := db.QueryRow(`
		SELECT id, title, description, input_format, output_format, sample_input, sample_output, time_limit, memory_limit, created_at
		FROM problems WHERE id = ?
	`, id).Scan(&p.ID, &p.Title, &p.Description, &p.InputFormat, &p.OutputFormat, &p.SampleInput, &p.SampleOutput, &p.TimeLimit, &p.MemoryLimit, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func getTestCases(problemID int) ([]TestCase, error) {
	rows, err := db.Query("SELECT id, problem_id, input, expected_output FROM test_cases WHERE problem_id = ?", problemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cases []TestCase
	for rows.Next() {
		var tc TestCase
		err := rows.Scan(&tc.ID, &tc.ProblemID, &tc.Input, &tc.ExpectedOutput)
		if err != nil {
			return nil, err
		}
		cases = append(cases, tc)
	}
	return cases, nil
}

func createSubmission(problemID int, code string, status string, timeUsed, memoryUsed int, judgeCases []JudgeCase) (int64, error) {
	res, err := db.Exec(`
		INSERT INTO submissions (problem_id, code, status, time_used, memory_used)
		VALUES (?, ?, ?, ?, ?)
	`, problemID, code, status, timeUsed, memoryUsed)
	if err != nil {
		return 0, err
	}
	submissionID, _ := res.LastInsertId()

	for _, jc := range judgeCases {
		_, err := db.Exec(`
			INSERT INTO judge_cases (submission_id, case_id, status, actual_output)
			VALUES (?, ?, ?, ?)
		`, submissionID, jc.CaseID, jc.Status, jc.ActualOutput)
		if err != nil {
			return submissionID, err
		}
	}

	return submissionID, nil
}

func getJudgeCases(submissionID int) ([]JudgeCase, error) {
	rows, err := db.Query(`
		SELECT id, submission_id, case_id, status, actual_output
		FROM judge_cases
		WHERE submission_id = ?
		ORDER BY id
	`, submissionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cases []JudgeCase
	for rows.Next() {
		var jc JudgeCase
		err := rows.Scan(&jc.ID, &jc.SubmissionID, &jc.CaseID, &jc.Status, &jc.ActualOutput)
		if err != nil {
			return nil, err
		}
		cases = append(cases, jc)
	}
	return cases, nil
}

func getSubmissions() ([]Submission, error) {
	rows, err := db.Query(`
		SELECT s.id, s.problem_id, p.title, s.code, s.status, s.time_used, s.memory_used, s.submitted_at
		FROM submissions s
		JOIN problems p ON s.problem_id = p.id
		ORDER BY s.submitted_at DESC
		LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var submissions []Submission
	for rows.Next() {
		var s Submission
		err := rows.Scan(&s.ID, &s.ProblemID, &s.ProblemTitle, &s.Code, &s.Status, &s.TimeUsed, &s.MemoryUsed, &s.SubmittedAt)
		if err != nil {
			return nil, err
		}
		s.JudgeCases, _ = getJudgeCases(s.ID)
		submissions = append(submissions, s)
	}
	return submissions, nil
}

func getRanking() (*Ranking, error) {
	var r Ranking
	db.QueryRow("SELECT COUNT(*) FROM submissions WHERE status = 'AC'").Scan(&r.ACCount)
	db.QueryRow("SELECT COUNT(*) FROM submissions").Scan(&r.SubmitCount)
	return &r, nil
}

type JudgeResult struct {
	Status     string      `json:"status"`
	TimeUsed   int         `json:"time_used"`
	MemoryUsed int         `json:"memory_used"`
	JudgeCases []JudgeCase `json:"judge_cases"`
}

func judgeCode(problemID int, code string) (*JudgeResult, error) {
	if err := checkSyntax(code); err != nil {
		return &JudgeResult{Status: "CE", TimeUsed: 0, MemoryUsed: 0, JudgeCases: []JudgeCase{}}, nil
	}

	testCases, err := getTestCases(problemID)
	if err != nil {
		return nil, err
	}

	problem, err := getProblem(problemID)
	if err != nil {
		return nil, err
	}

	totalTime := 0
	allPassed := true
	var judgeCases []JudgeCase

	for _, tc := range testCases {
		output, status, duration, err := runCode(code, tc.Input, problem.TimeLimit)
		caseStatus := "AC"
		
		if err != nil {
			if status == "TLE" {
				caseStatus = "TLE"
			} else {
				caseStatus = "RE"
			}
			allPassed = false
		} else if !compareOutput(output, tc.ExpectedOutput) {
			caseStatus = "WA"
			allPassed = false
		}

		actualOutput := output
		if len(actualOutput) > 100 {
			actualOutput = actualOutput[:100]
		}

		judgeCases = append(judgeCases, JudgeCase{
			CaseID:       tc.ID,
			Status:       caseStatus,
			ActualOutput: actualOutput,
		})

		totalTime += int(duration.Milliseconds())

		if !allPassed && (caseStatus == "TLE" || caseStatus == "RE") {
			finalStatus := caseStatus
			return &JudgeResult{Status: finalStatus, TimeUsed: totalTime, MemoryUsed: 0, JudgeCases: judgeCases}, nil
		}
	}

	finalStatus := "WA"
	if allPassed {
		finalStatus = "AC"
	}
	return &JudgeResult{Status: finalStatus, TimeUsed: totalTime, MemoryUsed: 0, JudgeCases: judgeCases}, nil
}

func checkSyntax(code string) error {
	tmpFile, err := os.CreateTemp("", "*.py")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	tmpFile.WriteString(code)
	tmpFile.Sync()

	cmd := exec.Command("python3", "-m", "py_compile", tmpFile.Name())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("syntax error: %s", stderr.String())
	}
	return nil
}

func runCode(code, input string, timeLimit int) (string, string, time.Duration, error) {
	tmpFile, err := os.CreateTemp("", "*.py")
	if err != nil {
		return "", "", 0, err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	tmpFile.WriteString(code)
	tmpFile.Sync()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeLimit)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "python3", tmpFile.Name())
	cmd.Stdin = strings.NewReader(input)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err = cmd.Run()
	duration := time.Since(start)

	if ctx.Err() == context.DeadlineExceeded {
		return "", "TLE", duration, fmt.Errorf("timeout")
	}

	if err != nil {
		return stderr.String(), "RE", duration, err
	}

	return stdout.String(), "OK", duration, nil
}

func compareOutput(actual, expected string) bool {
	actualLines := strings.Split(actual, "\n")
	expectedLines := strings.Split(expected, "\n")

	for i := range actualLines {
		actualLines[i] = strings.TrimRight(actualLines[i], " \t\r")
	}
	for i := range expectedLines {
		expectedLines[i] = strings.TrimRight(expectedLines[i], " \t\r")
	}

	var actualClean []string
	var expectedClean []string
	for _, line := range actualLines {
		if line != "" {
			actualClean = append(actualClean, line)
		}
	}
	for _, line := range expectedLines {
		if line != "" {
			expectedClean = append(expectedClean, line)
		}
	}

	return strings.Join(actualClean, "\n") == strings.Join(expectedClean, "\n")
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./static/index.html")
}

func problemsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodGet {
		problems, err := getProblems()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(problems)
	}
}

func problemHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid problem ID", http.StatusBadRequest)
		return
	}

	idStr := pathParts[2]
	var id int
	fmt.Sscanf(idStr, "%d", &id)

	if r.Method == http.MethodGet {
		problem, err := getProblem(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(problem)
	}
}

func submitHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ProblemID int    `json:"problem_id"`
		Code      string `json:"code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := judgeCode(req.ProblemID, req.Code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = createSubmission(req.ProblemID, req.Code, result.Status, result.TimeUsed, result.MemoryUsed, result.JudgeCases)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(result)
}

func submissionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodGet {
		submissions, err := getSubmissions()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(submissions)
	}
}

func rankingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method == http.MethodGet {
		ranking, err := getRanking()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(ranking)
	}
}
