package todo

import "github.com/shuaidd/wecom-core/types/common"

// 待办状态
const (
	TodoStatusDone  = 0 // 已完成
	TodoStatusDoing = 1 // 进行中
)

// GetTodoRequest 获取待办详情请求
type GetTodoRequest struct {
	TodoID string `json:"todo_id"` // 待办ID
}

// GetTodoResponse 获取待办详情响应
type GetTodoResponse struct {
	common.Response
	Content    string         `json:"content"`     // 待办内容
	Creator    string         `json:"creator"`     // 待办创建人ID
	Status     int            `json:"status"`      // 待办状态：0-已完成；1-进行中
	CreateTime int64          `json:"create_time"` // 待办创建时间戳
	Attendees  []TodoAttendee `json:"attendees"`   // 待办参与人列表
	EndTime    int64          `json:"end_time"`    // 待办截止时间戳
	Reminders  []TodoReminder `json:"reminders"`   // 提醒列表
}

// TodoAttendee 待办参与人
type TodoAttendee struct {
	UserID string `json:"userid"` // 待办参与人ID
	Status int    `json:"status"` // 参与人的待办状态：0-完成；1-进行中
}

// TodoReminder 待办提醒
type TodoReminder struct {
	RemindTime int64 `json:"remind_time"` // 提醒时间戳
}

// UpdateTodoRequest 更新待办请求
// 支持修改待办整体状态、待办参与人及其状态；仅允许修改当前应用创建的待办
type UpdateTodoRequest struct {
	TodoID    string         `json:"todo_id"`             // 待办ID
	Status    *int           `json:"status,omitempty"`    // 待办整体状态：0-完成；1-进行中
	Attendees []TodoAttendee `json:"attendees,omitempty"` // 待办参与人列表，最多支持20个参与人；不传或为空时不修改参与人列表
}

// UpdateTodoResponse 更新待办响应
type UpdateTodoResponse struct {
	common.Response
}
