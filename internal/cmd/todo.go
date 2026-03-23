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
	title, _ := cmd.Flags().GetString("title")
	desc, _ := cmd.Flags().GetString("desc")
	sort, _ := cmd.Flags().GetInt64("sort")
	expireAt, _ := cmd.Flags().GetString("expire_at")

	if taskType == "" {
		fmt.Printf("task_type is empty\n")
		return
	}

	switch taskType {
	case "list":
		taskMap, err := getTodoTaskMap(ctx)
		if err != nil {
			fmt.Printf("list todo tasks failed: %v\n", err)
			return
		}
		if len(taskMap) == 0 {
			fmt.Printf("no tasks found\n")
			return
		}
		fmt.Printf("=== 任务列表（共%d个任务） ===\n", len(taskMap))
		for taskId, taskData := range taskMap {
			statusStr := getStatusString(taskData.Status)
			fmt.Printf("task_id: %d, title: %s, sort: %d, status: %s, expire_at: %s\n",
				taskId, taskData.Title, taskData.Sort, statusStr, taskData.ExpireAt)
		}
		return
	case "get":
		taskData, err := getTodoTask(ctx, taskId)
		if err != nil {
			fmt.Printf("get todo task failed: %v\n", err)
			return
		}
		fmt.Printf("task_data: %+v\n", taskData)
		return
	case "create":
		res, err := createTodoTask(ctx, title, desc, sort, expireAt)
		if err != nil {
			fmt.Printf("create todo task failed: %v\n", err)
			return
		}
		fmt.Printf("create todo task success: %v\n", res)
		return
	case "sort":
		err := updateTaskSort(ctx, taskId, sort)
		if err != nil {
			fmt.Printf("update task sort failed: %v\n", err)
			return
		}
		fmt.Printf("update task sort success: task_id=%d, sort=%d\n", taskId, sort)
		return
	case "complete":
		err := completeTask(ctx, taskId)
		if err != nil {
			fmt.Printf("complete task failed: %v\n", err)
			return
		}
		fmt.Printf("complete task success: task_id=%d\n", taskId)
		return
	case "expire":
		count, err := expireTasks(ctx)
		if err != nil {
			fmt.Printf("expire tasks failed: %v\n", err)
			return
		}
		fmt.Printf("expire tasks success: %d tasks expired\n", count)
		return
	default:
		fmt.Printf("task_type: %s, task_id: %d, title: %s, desc: %s, sort: %d\n", taskType, taskId, title, desc, sort)
	}

}

// 获取状态字符串表示
func getStatusString(status int) string {
	switch status {
	case statusDeleted:
		return "已删除"
	case statusNormal:
		return "正常"
	case statusCompleted:
		return "已完成"
	case statusExpired:
		return "已过期"
	default:
		return "未知"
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
	ExpireAt    string `json:"expire_at"` // 过期时间，格式：2006-01-02 15:04:05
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
func createTodoTask(ctx context.Context, title, desc string, sort int64, expireAt string) (bool, error) {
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
		ExpireAt:  expireAt,
	}
	taskDataJson, err := json.Marshal(taskData)
	if err != nil {
		return false, fmt.Errorf("json marshal failed: %v", err)
	}

	// 更新redis(hset)
	res, err := webcache.RedisClient.HSet(ctx, getTodoTaskKey(ctx), taskId, string(taskDataJson)).Result()
	if err != nil {
		return false, fmt.Errorf("redis hset failed: %v", err)
	}
	return res == 1, nil
}

// 获取所有任务
func getTodoTaskMap(ctx context.Context) (map[int64]TaskData, error) {
	taskKey := getTodoTaskKey(ctx)
	taskDataJson, err := webcache.RedisClient.HGetAll(ctx, taskKey).Result()
	if err != nil {
		return nil, fmt.Errorf("redis hgetall failed: %v", err)
	}
	taskMap := make(map[int64]TaskData)
	for taskIdStr, taskDataJson := range taskDataJson {
		taskId := cast.ToInt64(taskIdStr)
		taskData := TaskData{}
		err := json.Unmarshal([]byte(taskDataJson), &taskData)
		if err != nil {
			continue // JSON解析错误跳过
		}
		taskMap[taskId] = taskData
	}
	return taskMap, nil
}

// 获取任务详情
func getTodoTask(ctx context.Context, taskId int64) (*TaskData, error) {
	if taskId == 0 {
		return nil, fmt.Errorf("task_id is empty")
	}
	taskMap, err := getTodoTaskMap(ctx)
	if err != nil {
		return nil, fmt.Errorf("get task map failed: %v", err)
	}
	taskData, exists := taskMap[taskId]
	if !exists {
		return nil, fmt.Errorf("task not found: task_id=%d", taskId)
	}
	return &taskData, nil
}

// 更新任务排序
func updateTaskSort(ctx context.Context, taskId int64, sort int64) error {
	if taskId == 0 {
		return fmt.Errorf("task_id is empty")
	}

	taskData, err := getTodoTask(ctx, taskId)
	if err != nil {
		return err
	}

	// 更新排序和更新时间
	taskData.Sort = sort
	taskData.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")

	taskDataJson, err := json.Marshal(taskData)
	if err != nil {
		return fmt.Errorf("json marshal failed: %v", err)
	}

	// 更新redis
	_, err = webcache.RedisClient.HSet(ctx, getTodoTaskKey(ctx), taskId, string(taskDataJson)).Result()
	if err != nil {
		return fmt.Errorf("redis hset failed: %v", err)
	}
	return nil
}

// 标记任务完成
func completeTask(ctx context.Context, taskId int64) error {
	if taskId == 0 {
		return fmt.Errorf("task_id is empty")
	}

	taskData, err := getTodoTask(ctx, taskId)
	if err != nil {
		return err
	}

	// 更新状态为已完成
	taskData.Status = statusCompleted
	taskData.CompletedAt = time.Now().Format("2006-01-02 15:04:05")
	taskData.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")

	taskDataJson, err := json.Marshal(taskData)
	if err != nil {
		return fmt.Errorf("json marshal failed: %v", err)
	}

	// 更新redis
	_, err = webcache.RedisClient.HSet(ctx, getTodoTaskKey(ctx), taskId, string(taskDataJson)).Result()
	if err != nil {
		return fmt.Errorf("redis hset failed: %v", err)
	}
	return nil
}

// 检测并标记过期任务
func expireTasks(ctx context.Context) (int, error) {
	taskMap, err := getTodoTaskMap(ctx)
	if err != nil {
		return 0, fmt.Errorf("get task map failed: %v", err)
	}

	now := time.Now()
	expiredCount := 0

	for taskId, taskData := range taskMap {
		// 只检查状态为正常的任务
		if taskData.Status != statusNormal {
			continue
		}

		// 如果设置了过期时间，检查是否过期
		if taskData.ExpireAt != "" {
			expireTime, err := time.ParseInLocation("2006-01-02 15:04:05", taskData.ExpireAt, time.Local)
			if err != nil {
				continue // 时间格式错误跳过
			}

			if now.After(expireTime) {
				// 标记为过期
				taskData.Status = statusExpired
				taskData.UpdatedAt = now.Format("2006-01-02 15:04:05")

				taskDataJson, err := json.Marshal(taskData)
				if err != nil {
					continue
				}

				_, err = webcache.RedisClient.HSet(ctx, getTodoTaskKey(ctx), taskId, string(taskDataJson)).Result()
				if err != nil {
					continue
				}
				expiredCount++
			}
		}
	}

	return expiredCount, nil
}
