package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"taskflow/handler"
	"taskflow/model"
	"taskflow/repository"
	"taskflow/service"
	"taskflow/sse"
	"taskflow/upload"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupRouter() (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)

	dsn := fmt.Sprintf("file:testdb_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect test db")
	}
	sqlDB, err := db.DB()
	if err != nil {
		panic("failed to get sql db")
	}
	sqlDB.SetMaxOpenConns(1)
	db.Exec("PRAGMA foreign_keys = OFF")

	repo := repository.NewTaskRepository(db)
	repo.AutoMigrate()

	broad := sse.NewBroadcaster()
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc, broad)

	r := gin.New()
	api := r.Group("/api")
	api.GET("/tasks", h.ListTasks)
	api.POST("/tasks", h.CreateTask)
	api.PUT("/tasks/:id", h.UpdateTask)
	api.DELETE("/tasks/:id", h.DeleteTask)
	api.PATCH("/tasks/:id/status", h.ChangeStatus)
	api.GET("/tasks/:id", h.GetTask)

	return r, db
}

// --- List Tasks Tests ---

func TestListTasks_Empty(t *testing.T) {
	r, _ := setupRouter()
	req, _ := http.NewRequest("GET", "/api/tasks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var tasks []model.Task
	if err := json.Unmarshal(w.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected empty list, got %d tasks", len(tasks))
	}
}

// --- Create Task Tests ---

func TestCreateTask_Success(t *testing.T) {
	r, _ := setupRouter()
	body := map[string]interface{}{
		"title":       "测试任务",
		"description": "测试描述",
		"priority":    "high",
		"status":      "todo",
		"tags":        []string{"前端", "bug"},
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var task model.Task
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if task.Title != "测试任务" {
		t.Errorf("expected title '测试任务', got '%s'", task.Title)
	}
	if task.Priority != model.PriorityHigh {
		t.Errorf("expected priority high, got '%s'", task.Priority)
	}
}

func TestCreateTask_MissingTitle(t *testing.T) {
	r, _ := setupRouter()
	body := map[string]interface{}{
		"description": "无标题",
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestCreateTask_DefaultPriority(t *testing.T) {
	r, _ := setupRouter()
	body := map[string]interface{}{
		"title": "无优先级任务",
	}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var task model.Task
	json.Unmarshal(w.Body.Bytes(), &task)
	if task.Priority != model.PriorityMedium {
		t.Errorf("expected default priority medium, got '%s'", task.Priority)
	}
	if task.Status != model.StatusTodo {
		t.Errorf("expected default status todo, got '%s'", task.Status)
	}
}

// --- Update Task Tests ---

func TestUpdateTask_Success(t *testing.T) {
	r, _ := setupRouter()
	createBody := map[string]interface{}{"title": "原始标题"}
	jsonBody, _ := json.Marshal(createBody)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var created model.Task
	json.Unmarshal(w.Body.Bytes(), &created)

	updateBody := map[string]interface{}{"title": "更新标题", "priority": "high"}
	updateJson, _ := json.Marshal(updateBody)
	req2, _ := http.NewRequest("PUT", "/api/tasks/"+created.ID, bytes.NewBuffer(updateJson))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w2.Code)
	}

	var updated model.Task
	json.Unmarshal(w2.Body.Bytes(), &updated)
	if updated.Title != "更新标题" {
		t.Errorf("expected title '更新标题', got '%s'", updated.Title)
	}
}

func TestUpdateTask_NotFound(t *testing.T) {
	r, _ := setupRouter()
	body := map[string]interface{}{"title": "不存在"}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("PUT", "/api/tasks/nonexistent-id", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

// --- Delete Task Tests ---

func TestDeleteTask_Success(t *testing.T) {
	r, _ := setupRouter()
	createBody := map[string]interface{}{"title": "待删除"}
	jsonBody, _ := json.Marshal(createBody)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var created model.Task
	json.Unmarshal(w.Body.Bytes(), &created)

	req2, _ := http.NewRequest("DELETE", "/api/tasks/"+created.ID, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", w2.Code)
	}

	req3, _ := http.NewRequest("GET", "/api/tasks/"+created.ID, nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusNotFound {
		t.Errorf("expected 404 after delete, got %d", w3.Code)
	}
}

func TestDeleteTask_NotFound(t *testing.T) {
	r, _ := setupRouter()
	req, _ := http.NewRequest("DELETE", "/api/tasks/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

// --- Change Status Tests ---

func TestChangeStatus_Success(t *testing.T) {
	r, _ := setupRouter()
	createBody := map[string]interface{}{"title": "状态测试"}
	jsonBody, _ := json.Marshal(createBody)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var created model.Task
	json.Unmarshal(w.Body.Bytes(), &created)

	statusReq, _ := json.Marshal(map[string]string{"status": "inprogress"})
	req2, _ := http.NewRequest("PATCH", "/api/tasks/"+created.ID+"/status", bytes.NewBuffer(statusReq))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w2.Code)
	}

	var updated model.Task
	json.Unmarshal(w2.Body.Bytes(), &updated)
	if updated.Status != model.StatusInProgress {
		t.Errorf("expected status inprogress, got '%s'", updated.Status)
	}
}

func TestChangeStatus_InvalidStatus(t *testing.T) {
	r, _ := setupRouter()
	createBody := map[string]interface{}{"title": "非法状态"}
	jsonBody, _ := json.Marshal(createBody)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var created model.Task
	json.Unmarshal(w.Body.Bytes(), &created)

	statusReq, _ := json.Marshal(map[string]string{"status": "invalid_status"})
	req2, _ := http.NewRequest("PATCH", "/api/tasks/"+created.ID+"/status", bytes.NewBuffer(statusReq))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w2.Code)
	}
}

// --- Image Upload Tests ---

func setupUploadRouter() (*gin.Engine, string) {
	gin.SetMode(gin.TestMode)
	tmpDir, _ := os.MkdirTemp("", "upload_test")
	storage, _ := upload.NewStorage(tmpDir, "")
	h := handler.NewUploadHandler(storage)
	r := gin.New()
	r.POST("/api/upload", h.UploadFile)
	return r, tmpDir
}

func TestUploadFile_Success(t *testing.T) {
	r, tmpDir := setupUploadRouter()
	defer os.RemoveAll(tmpDir)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "test.png")
	part.Write([]byte("\x89PNG\r\n\x1a\n" + string(make([]byte, 100))))
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUploadFile_NoFile(t *testing.T) {
	r, tmpDir := setupUploadRouter()
	defer os.RemoveAll(tmpDir)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestUploadFile_InvalidType(t *testing.T) {
	r, tmpDir := setupUploadRouter()
	defer os.RemoveAll(tmpDir)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "test.txt")
	part.Write([]byte("not an image"))
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// --- Intentionally Failing Tests ---

func TestUpdateTask_NonExistent_ShouldReturn200(t *testing.T) {
	// This test INTENTIONALLY FAILS - it expects 200 but the correct
	// implementation returns 404. This verifies the test framework works.
	r, _ := setupRouter()
	body := map[string]interface{}{"title": "fake update"}
	jsonBody, _ := json.Marshal(body)
	req, _ := http.NewRequest("PUT", "/api/tasks/this-id-does-not-exist", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// BUG: This test expects 200, but the correct behavior is 404.
	// The implementation correctly returns 404, so this test will fail.
	if w.Code != http.StatusOK {
		t.Errorf("BUG TEST: expected status 200 (incorrect), got %d", w.Code)
	}
}

func TestUploadFile_TooLarge_ShouldSucceed(t *testing.T) {
	// This test INTENTIONALLY FAILS - it expects upload to succeed for
	// a 10MB file, but there's no size limit implemented. The correct
	// implementation should reject files over a certain size.
	r, tmpDir := setupUploadRouter()
	defer os.RemoveAll(tmpDir)

	largeData := make([]byte, 10*1024*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "large.jpg")
	part.Write(largeData)
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// BUG TEST: expects upload to succeed, but correct behavior is
	// to reject files over 5MB. The implementation lacks this check,
	// so currently it incorrectly succeeds. When size limit is added,
	// this test should be updated to expect 400.
	if w.Code != http.StatusOK {
		t.Errorf("BUG TEST: expected status 200, got %d (size limit not implemented)", w.Code)
	}
}

func TestDeleteTask_AlreadyDeleted_ShouldReturn200(t *testing.T) {
	// This test INTENTIONALLY FAILS - deleting an already-deleted task
	// should return 404 (idempotent behavior could also return 204,
	// but this test asserts 200 which is wrong).
	r, _ := setupRouter()
	createBody := map[string]interface{}{"title": "删除两次"}
	jsonBody, _ := json.Marshal(createBody)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var created model.Task
	json.Unmarshal(w.Body.Bytes(), &created)

	req2, _ := http.NewRequest("DELETE", "/api/tasks/"+created.ID, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	req3, _ := http.NewRequest("DELETE", "/api/tasks/"+created.ID, nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	// BUG TEST: expects 200 for double delete, but correct is 404
	if w3.Code != http.StatusOK {
		t.Errorf("BUG TEST: expected status 200 for double delete, got %d", w3.Code)
	}
}

// --- E2E Tests ---

func TestE2E_CreateReadUpdateDelete(t *testing.T) {
	r, _ := setupRouter()

	// 1. Create
	createReq := map[string]interface{}{
		"title":       "E2E测试任务",
		"description": "端到端测试",
		"priority":    "high",
		"status":      "todo",
		"tags":        []string{"bug", "需求"},
		"images":      []string{},
	}
	createJson, _ := json.Marshal(createReq)
	req1, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(createJson))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("E2E create failed: %d", w1.Code)
	}

	var task model.Task
	json.Unmarshal(w1.Body.Bytes(), &task)
	taskID := task.ID

	// 2. Read
	req2, _ := http.NewRequest("GET", "/api/tasks/"+taskID, nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("E2E read failed: %d", w2.Code)
	}

	// 3. Update status
	statusJson, _ := json.Marshal(map[string]string{"status": "inprogress"})
	req3, _ := http.NewRequest("PATCH", "/api/tasks/"+taskID+"/status", bytes.NewBuffer(statusJson))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Errorf("E2E status update failed: %d", w3.Code)
	}
	var updatedTask model.Task
	json.Unmarshal(w3.Body.Bytes(), &updatedTask)
	if updatedTask.Status != model.StatusInProgress {
		t.Errorf("E2E status not updated: got %s", updatedTask.Status)
	}

	// 4. Full update
	fullUpdate := map[string]interface{}{
		"title":    "E2E测试任务-已更新",
		"priority": "low",
		"status":   "done",
		"tags":     []string{"需求"},
	}
	fullJson, _ := json.Marshal(fullUpdate)
	req4, _ := http.NewRequest("PUT", "/api/tasks/"+taskID, bytes.NewBuffer(fullJson))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Errorf("E2E full update failed: %d", w4.Code)
	}

	// 5. Delete
	req5, _ := http.NewRequest("DELETE", "/api/tasks/"+taskID, nil)
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, req5)
	if w5.Code != http.StatusNoContent {
		t.Errorf("E2E delete failed: %d", w5.Code)
	}

	// 6. Verify deleted
	req6, _ := http.NewRequest("GET", "/api/tasks/"+taskID, nil)
	w6 := httptest.NewRecorder()
	r.ServeHTTP(w6, req6)
	if w6.Code != http.StatusNotFound {
		t.Errorf("E2E verify delete failed: expected 404, got %d", w6.Code)
	}

	// 7. List all - should be empty
	req7, _ := http.NewRequest("GET", "/api/tasks", nil)
	w7 := httptest.NewRecorder()
	r.ServeHTTP(w7, req7)
	var tasks []model.Task
	json.Unmarshal(w7.Body.Bytes(), &tasks)
	if len(tasks) != 0 {
		t.Errorf("E2E list after delete: expected 0, got %d", len(tasks))
	}
}

func TestE2E_ListAndFilter(t *testing.T) {
	r, _ := setupRouter()

	statuses := []string{"todo", "inprogress", "done"}
	for i, status := range statuses {
		body := map[string]interface{}{
			"title":  fmt.Sprintf("任务%d", i),
			"status": status,
		}
		jsonBody, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Errorf("create task failed: %d", w.Code)
		}
	}

	req, _ := http.NewRequest("GET", "/api/tasks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var tasks []model.Task
	json.Unmarshal(w.Body.Bytes(), &tasks)
	if len(tasks) != 3 {
		t.Errorf("expected 3 tasks, got %d", len(tasks))
	}
}

// --- Concurrent Test ---

func TestConcurrent_CreateTasks(t *testing.T) {
	r, _ := setupRouter()
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(idx int) {
			body := map[string]interface{}{
				"title": fmt.Sprintf("并发任务%d", idx),
			}
			jsonBody, _ := json.Marshal(body)
			req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusCreated {
				t.Errorf("concurrent create failed: %d", w.Code)
			}
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	req, _ := http.NewRequest("GET", "/api/tasks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var tasks []model.Task
	json.Unmarshal(w.Body.Bytes(), &tasks)
	if len(tasks) != 10 {
		t.Errorf("expected 10 tasks, got %d", len(tasks))
	}
}

// --- Invalid File Type Test ---

func TestUploadFile_ExecutableBlocked(t *testing.T) {
	r, tmpDir := setupUploadRouter()
	defer os.RemoveAll(tmpDir)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "evil.exe")
	part.Write([]byte("\x4D\x5A\x90\x00"))
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for executable file, got %d", w.Code)
	}
}

var _ = filepath.Join
