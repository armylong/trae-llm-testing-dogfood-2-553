package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/trae-llm-testing-dogfood-2-553/internal/common/webcache"
	"github.com/spf13/cast"
	"github.com/spf13/cobra"
)

func TodoHandler(cmd *cobra.Command, args []string) {
	ctx := cmd.Context()

	taskType := ""
	if len(args) > 0 {
		taskType = args[0]
	}
	taskId, _ := cmd.Flags().GetInt64("task_id")
	fmt.Printf("task_id: %d\n", taskId)
	title, _ := cmd.Flags().GetString("title")
	desc, _ := cmd.Flags().GetString("desc")
	sort, _ := cmd.Flags().GetInt64("sort")

	if taskType == "" {
		fmt.Printf("task_type is empty\n")
		return
	}

	switch taskType {
	case "get":
		taskData, err := getTodoTask(ctx, taskId)
		if err != nil {
			fmt.Printf("get todo task failed: %v\n", err)
			return
		}
		fmt.Printf("task_data: %v\n", taskData)
		return
	case "create":
		res, err := createTodoTask(ctx, title, desc, sort)
		if err != nil {
			fmt.Printf("create todo task failed: %v\n", err)
			return
		}
		fmt.Printf("create todo task success: %v\n", res)
		return
	default:
		fmt.Printf("task_type: %s, task_id: %d, title: %s, desc: %s, sort: %d\n", taskType, taskId, title, desc, sort)
	}

}

type TodoTaskRequest struct {
	TaskType     string    `json:"task_type"`
	TaskId       int64     `json:"task_id"`
	TaskData     *TaskData `json:"task_data"`
	TaskDataJson string    `json:"task_data_json"`
}

type TaskData struct {
	Title       string `json:"title"`
	Desc        string `json:"desc"`
	Sort        int64  `json:"sort"`   // 数字越大越靠前
	Status      int    `json:"status"` // 0已删除 1正常 2已完成 3已过期
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	DeletedAt   string `json:"deleted_at"`
	CompletedAt string `json:"completed_at"`
}

const (
	statusDeleted   = 0
	statusNormal    = 1
	statusCompleted = 2
	statusExpired   = 3
)

func getTodoTaskKey(ctx context.Context) string {
	return "todo:task:map"
}

// 生成任务id
func generateTaskId(ctx context.Context) int64 {
	return cast.ToInt64(time.Now().Format("20060102150405"))
}

// 创建任务
func createTodoTask(ctx context.Context, title, desc string, sort int64) (bool, error) {
	if title == "" {
		return false, fmt.Errorf("title is empty")
	}
	if desc == "" {
		return false, fmt.Errorf("desc is empty")
	}

	// 生成任务id
	taskId := generateTaskId(ctx)

	taskData := &TaskData{
		Title:     title,
		Desc:      desc,
		Sort:      sort,
		Status:    statusNormal,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	taskDataJson, _ := json.Marshal(taskData)

	// 更新redis(hset)
	res, err := webcache.RedisClient.HSet(ctx, getTodoTaskKey(ctx), taskId, string(taskDataJson)).Result()
	return res == 1, err
}

// 获取所有任务
func getTodoTaskMap(ctx context.Context) (map[int64]TaskData, error) {
	taskKey := getTodoTaskKey(ctx)
	taskDataJson, err := webcache.RedisClient.HGetAll(ctx, taskKey).Result()
	taskMap := make(map[int64]TaskData)
	for taskIdStr, taskDataJson := range taskDataJson {
		taskId := cast.ToInt64(taskIdStr)
		taskData := TaskData{}
		json.Unmarshal([]byte(taskDataJson), &taskData)
		taskMap[taskId] = taskData
	}
	return taskMap, err
}

// 获取任务详情
func getTodoTask(ctx context.Context, taskId int64) (*TaskData, error) {
	if taskId == 0 {
		return nil, fmt.Errorf("task_id is empty")
	}
	taskMap, err := getTodoTaskMap(ctx)
	fmt.Printf("task_map: %v\n", taskMap)
	if err != nil {
		return nil, err
	}
	taskData := taskMap[taskId]
	return &taskData, nil
}
