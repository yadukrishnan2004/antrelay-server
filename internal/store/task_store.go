package store

import (
    "database/sql"
    "fmt"
    "time"

    _ "github.com/mattn/go-sqlite3" 
)

// Task represents a task row in the database.
type Task struct {
	ID           string
	FunctionName string
	Input        []byte
	Queue        string
	MaxRetries   int
	RetryCount   int
	Status       string // pending, running, done, failed
	CreatedAt    time.Time
}

// Result represents a result row in the database.
type Result struct {
	TaskID    string
	Output    []byte
	Error     string
	Success   bool
	CreatedAt time.Time
}

// TaskStore handles all database operations for tasks and results.
type TaskStore struct{
	db *sql.DB
}

func New(dbPath string) (*TaskStore,error){
	db, err :=sql.Open("sqlite3",dbPath)
	if err != nil{
		return nil,fmt.Errorf("store: failed to open database: %w",err)
	}

	store := &TaskStore{db: db}

	if err := store.migrate(); err != nil {
		return nil,fmt.Errorf("store: migration failed: %w", err)
	}

	return  store, nil
}

func (s *TaskStore) migrate() error {
	_, err:= s.db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks (
			id            TEXT PRIMARY KEY, 
			function_name TEXT NOT NULL,
			input         BLOB,
			queue         TEXT NOT NULL,
			max_retries   INTEGER DEFAULT 3,
			retry_count   INTEGER DEFAULT 0,
			status        TEXT DEFAULT 'pending',
			created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
		);


		CREATE TABLE IF NOT EXISTS results (
			task_id    TEXT PRIMARY KEY,
			output     BLOB,
			error      TEXT,
			success    BOOLEAN,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	return err
}

func (s *TaskStore) NextTask(queue string) (*Task, error){
	row := s.db.QueryRow(`
		SELECT id, function_name, input, queue, max_retries, retry_count
		FROM tasks
		WHERE queue = ? AND status = 'pending'
		ORDER BY created_at ASC
		LIMIT 1
	`,queue)

	t := &Task{}
	err := row.Scan(
		&t.ID,
		&t.FunctionName,
		&t.Input,
		&t.Queue,
		&t.MaxRetries,
		&t.RetryCount,
	)

	if err == sql.ErrNoRows {
		return nil, nil // no task available, not an error
	}

	if err != nil {
		return nil, fmt.Errorf("store: failed to fetch task: %w", err)
	}

	_, err = s.db.Exec(`
		UPDATE tasks SET status = 'running' WHERE id = ? 
	`, t.ID)

	return t, err
}


func (s *TaskStore) SaveResult(r *Result) error {

	_, err := s.db.Exec(`
		INSERT INTO results (task_id, output, error, success, created_at)
		VALUES (?, ?, ?, ?, ?)
	`,r.TaskID,r.Output,r.Error,r.Success,r.CreatedAt)

	if err != nil {
		return fmt.Errorf("store: failed to save result: %w",err)
	}

	status := "done"
	if !r.Success {
		status = "failed"
	}

	_, err = s.db.Exec(`
		UPDATE tasks SET status = ? WHERE id = ?;
	`, status, r.TaskID)

	return err
	
}

func (s *TaskStore) RequeueTask(taskID string) error {
	_, err := s.db.Exec(`
		UPDATE tasks
		SET status = 'pending', retry_count = retry_count + 1
		WHERE id = ?
	`, taskID)
	return err
}


func (s *TaskStore) CreateTask(t *Task) error {
	_, err := s.db.Exec(`
		INSERT INTO tasks (id, function_name, input, queue, max_retries, created_at)
		VALUES (?, ?, ?, ?, ?, ?);
	`, t.ID, t.FunctionName, t.Input, t.Queue, t.MaxRetries, t.CreatedAt)
	return err
}



//pending → running → done
//                  → failed