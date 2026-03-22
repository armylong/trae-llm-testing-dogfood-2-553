package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/armylong/trae-llm-testing-dogfood-2-553/internal/common/webcache"
	"github.com/spf13/cobra"
)

func Todo(cmd *cobra.Command, args []string) {
	ctx := cmd.Context()

	taskType, _ := cmd.Flags().GetString("task_type")
	taskId, _ := cmd.Flags().GetUint64("task_id")
	taskData, _ := cmd.Flags().GetString("task_data")

	todoTask := &TodoTask{
		TaskType: taskType,
		TaskId:   int64(taskId),
		TaskData: &TodoTaskData{},
	}
	todoTask.TaskData, _ = json.Unmarshal([]byte(taskData), todoTask.TaskData)

	switch taskType {
	case "create":
		todoTask.TaskData.Title = taskData
	case "update":
		todoTask.TaskData.Description = taskData
	case "delete":
		todoTask.TaskData.DeletedAt = taskData
	case "complete":
		todoTask.TaskData.CompletedAt = taskData
	default:
		fmt.Printf("task_type: %s, task_id: %d, task_data: %s\n", taskType, taskId, taskData)
	}

}

type TodoTask struct {
	TaskType string        `json:"task_type"`
	TaskId   int64         `json:"task_id"`
	TaskData *TodoTaskData `json:"task_data"`
}

type TodoTaskData struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	DeletedAt   string `json:"deleted_at"`
	CompletedAt string `json:"completed_at"`
}

func (t *TodoTask) GetTaskKey(ctx context.Context) string {
	return fmt.Sprintf("todo:%s:%d", t.TaskType, t.TaskId)
}

func (t *TodoTask) GetTaskData(ctx context.Context) *TodoTaskData {
	taskKey := t.GetTaskKey(ctx)
	taskDataJson, _ := webcache.RedisClient.Get(ctx, taskKey).Result()

	taskData := &TodoTaskData{}
	json.Unmarshal([]byte(taskDataJson), taskData)
	return taskData
}

func (t *TodoTask) SetTaskData(ctx context.Context, taskData *TodoTaskData) {
	taskKey := t.GetTaskKey(ctx)
	taskDataJson, _ := json.Marshal(taskData)
	webcache.RedisClient.Set(ctx, taskKey, string(taskDataJson), 0)
}

func (t *TodoTask) DeleteTaskData(ctx context.Context) {
	taskKey := t.GetTaskKey(ctx)
	webcache.RedisClient.Del(ctx, taskKey)
}
