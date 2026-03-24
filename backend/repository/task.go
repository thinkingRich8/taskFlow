package repository

import (
	"time"

	"taskflow/model"

	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&model.Task{})
}

func (r *TaskRepository) FindAll() ([]model.Task, error) {
	var tasks []model.Task
	err := r.db.Order("created_at desc").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) FindByID(id string) (*model.Task, error) {
	var task model.Task
	err := r.db.First(&task, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) Create(task *model.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) Update(task *model.Task) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) Delete(id string) error {
	return r.db.Delete(&model.Task{}, "id = ?", id).Error
}

func (r *TaskRepository) FindOlderThan(t time.Time) ([]model.Task, error) {
	var tasks []model.Task
	err := r.db.Where("created_at < ?", t).Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) DeleteMany(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.Delete(&model.Task{}, "id IN ?", ids).Error
}
