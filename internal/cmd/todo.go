package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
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
		fmt.Println("❌ task_type 不能为空")
		fmt.Println("可用命令: get, create, sort, complete, expire, list")
		return
	}

	switch taskType {
	case "get":
		taskData, err := getTodoTask(ctx, taskId)
		if err != nil {
			fmt.Printf("❌ 获取任务失败: %v\n", err)
			return
		}
		printTaskDetail(taskId, taskData)
		return
	case "create":
		res, err := createTodoTask(ctx, title, desc, sort, expireAt)
		if err != nil {
			fmt.Printf("❌ 创建任务失败: %v\n", err)
			return
		}
		if res {
			fmt.Println("✅ 任务创建成功")
		}
		return
	case "sort":
		err := sortTodoTask(ctx, taskId, sort)
		if err != nil {
			fmt.Printf("❌ 设置排序失败: %v\n", err)
			return
		}
		fmt.Println("✅ 排序设置成功")
		return
	case "complete":
		err := completeTodoTask(ctx, taskId)
		if err != nil {
			fmt.Printf("❌ 标记完成失败: %v\n", err)
			return
		}
		fmt.Println("✅ 任务已标记为完成")
		return
	case "expire":
		count, err := expireTodoTasks(ctx)
		if err != nil {
			fmt.Printf("❌ 检测过期任务失败: %v\n", err)
			return
		}
		fmt.Printf("✅ 已标记 %d 个过期任务\n", count)
		return
	case "list":
		tasks, err := getTodoTaskMap(ctx)
		if err != nil {
			fmt.Printf("❌ 获取任务列表失败: %v\n", err)
			return
		}
		printTaskList(tasks)
		return
	default:
		fmt.Printf("❌ 未知的 task_type: %s\n", taskType)
		fmt.Println("可用命令: get, create, sort, complete, expire, list")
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
	ExpireAt    string `json:"expire_at"`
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
func createTodoTask(ctx context.Context, title, desc string, sort int64, expireAt string) (bool, error) {
	if title == "" {
		return false, fmt.Errorf("title is empty")
	}
	if desc == "" {
		return false, fmt.Errorf("desc is empty")
	}

	taskId := generateTaskId(ctx)

	taskData := &TaskData{
		Title:     title,
		Desc:      desc,
		Sort:      sort,
		Status:    statusNormal,
		ExpireAt:  expireAt,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	taskDataJson, err := json.Marshal(taskData)
	if err != nil {
		return false, fmt.Errorf("json marshal failed: %v", err)
	}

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
	for taskIdStr, taskJson := range taskDataJson {
		taskId := cast.ToInt64(taskIdStr)
		taskData := TaskData{}
		if err := json.Unmarshal([]byte(taskJson), &taskData); err != nil {
			continue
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
		return nil, err
	}
	taskData, ok := taskMap[taskId]
	if !ok {
		return nil, fmt.Errorf("task not found")
	}
	return &taskData, nil
}

// updateTodoTask 更新任务数据
func updateTodoTask(ctx context.Context, taskId int64, taskData *TaskData) error {
	taskData.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	taskDataJson, err := json.Marshal(taskData)
	if err != nil {
		return fmt.Errorf("json marshal failed: %v", err)
	}
	_, err = webcache.RedisClient.HSet(ctx, getTodoTaskKey(ctx), taskId, string(taskDataJson)).Result()
	if err != nil {
		return fmt.Errorf("redis hset failed: %v", err)
	}
	return nil
}

// sortTodoTask 设置单个任务的排序值
func sortTodoTask(ctx context.Context, taskId int64, sortValue int64) error {
	if taskId == 0 {
		return fmt.Errorf("task_id is empty")
	}
	taskData, err := getTodoTask(ctx, taskId)
	if err != nil {
		return err
	}
	taskData.Sort = sortValue
	return updateTodoTask(ctx, taskId, taskData)
}

// completeTodoTask 标记任务为完成状态
func completeTodoTask(ctx context.Context, taskId int64) error {
	if taskId == 0 {
		return fmt.Errorf("task_id is empty")
	}
	taskData, err := getTodoTask(ctx, taskId)
	if err != nil {
		return err
	}
	if taskData.Status == statusDeleted {
		return fmt.Errorf("task is deleted")
	}
	taskData.Status = statusCompleted
	taskData.CompletedAt = time.Now().Format("2006-01-02 15:04:05")
	return updateTodoTask(ctx, taskId, taskData)
}

// expireTodoTasks 检测并标记所有过期任务
func expireTodoTasks(ctx context.Context) (int, error) {
	taskMap, err := getTodoTaskMap(ctx)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	expiredCount := 0
	for taskId, taskData := range taskMap {
		if taskData.Status != statusNormal {
			continue
		}
		if taskData.ExpireAt == "" {
			continue
		}
		expireTime, err := time.Parse("2006-01-02 15:04:05", taskData.ExpireAt)
		if err != nil {
			continue
		}
		if now.After(expireTime) {
			taskData.Status = statusExpired
			if err := updateTodoTask(ctx, taskId, &taskData); err != nil {
				continue
			}
			expiredCount++
		}
	}
	return expiredCount, nil
}

// printTaskList 打印任务列表
func printTaskList(tasks map[int64]TaskData) {
	if len(tasks) == 0 {
		fmt.Println("📋 暂无任务")
		return
	}
	type taskItem struct {
		id   int64
		data TaskData
	}
	var items []taskItem
	for id, data := range tasks {
		items = append(items, taskItem{id: id, data: data})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].data.Sort > items[j].data.Sort
	})
	fmt.Println("📋 任务列表:")
	fmt.Println("─────────────────────────────────────────────────────────────")
	for _, item := range items {
		statusStr := getStatusString(item.data.Status)
		expireStr := ""
		if item.data.ExpireAt != "" {
			expireStr = fmt.Sprintf(" | 过期时间: %s", item.data.ExpireAt)
		}
		fmt.Printf("ID: %d | 标题: %s | 状态: %s | 排序: %d%s\n",
			item.id, item.data.Title, statusStr, item.data.Sort, expireStr)
	}
	fmt.Println("─────────────────────────────────────────────────────────────")
	fmt.Printf("共 %d 个任务\n", len(items))
}

// printTaskDetail 打印任务详情
func printTaskDetail(taskId int64, taskData *TaskData) {
	if taskData == nil {
		fmt.Println("❌ 任务不存在")
		return
	}
	fmt.Println("📋 任务详情:")
	fmt.Println("─────────────────────────────────────────────────────────────")
	fmt.Printf("ID:          %d\n", taskId)
	fmt.Printf("标题:        %s\n", taskData.Title)
	fmt.Printf("描述:        %s\n", taskData.Desc)
	fmt.Printf("状态:        %s\n", getStatusString(taskData.Status))
	fmt.Printf("排序:        %d\n", taskData.Sort)
	if taskData.ExpireAt != "" {
		fmt.Printf("过期时间:    %s\n", taskData.ExpireAt)
	}
	fmt.Printf("创建时间:    %s\n", taskData.CreatedAt)
	fmt.Printf("更新时间:    %s\n", taskData.UpdatedAt)
	if taskData.CompletedAt != "" {
		fmt.Printf("完成时间:    %s\n", taskData.CompletedAt)
	}
	fmt.Println("─────────────────────────────────────────────────────────────")
}

// getStatusString 获取状态字符串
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
