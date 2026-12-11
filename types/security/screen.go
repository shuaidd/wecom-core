package security

import "github.com/shuaidd/wecom-core/types/common"

// GetScreenOperRecordRequest 获取截屏/录屏操作记录请求
type GetScreenOperRecordRequest struct {
	StartTime        int64    `json:"start_time"`                   // 开始时间
	EndTime          int64    `json:"end_time"`                     // 结束时间，开始时间到结束时间的范围不能超过14天
	UserIDList       []string `json:"userid_list,omitempty"`        // 需要查询的截屏操作者的userid，单次最多可以传100个用户
	DepartmentIDList []int    `json:"department_id_list,omitempty"` // 需要查询的截屏操作者部门的department_id，单次最多可以传100个部门id
	ScreenShotType   int      `json:"screen_shot_type,omitempty"`   // 截屏内容的类型，不设置默认为全部
	Cursor           string   `json:"cursor,omitempty"`             // 由企业微信后台返回，第一次调用可不填
	Limit            int      `json:"limit,omitempty"`              // 限制返回的条数，最多设置为1000
}

// GetScreenOperRecordResponse 获取截屏/录屏操作记录响应
type GetScreenOperRecordResponse struct {
	common.Response
	HasMore    bool               `json:"has_more"`    // 是否还有更多数据
	NextCursor string             `json:"next_cursor"` // 下一次调用将该值填到cursor字段
	RecordList []ScreenOperRecord `json:"record_list"` // 记录列表
}

// ScreenOperRecord 截屏/录屏操作记录
type ScreenOperRecord struct {
	Time              int64             `json:"time"`                  // 操作时间
	UserID            string            `json:"userid"`                // 企业用户账号id
	DepartmentID      int               `json:"department_id"`         // 企业用户部门id
	ScreenShotType    int               `json:"screen_shot_type"`      // 截屏内容的类型
	ScreenShotContent string            `json:"screen_shot_content"`   // 截屏内容
	System            string            `json:"system"`                // 企业用户的操作系统
	OperationType     int               `json:"operation_type"`        // 操作类型：0-截屏；1-录屏
	DeviceInfo        *ScreenDeviceInfo `json:"device_info,omitempty"` // 设备信息
	IP                string            `json:"ip,omitempty"`          // 设备IP和地址
}

// ScreenDeviceInfo 截屏/录屏操作设备信息
type ScreenDeviceInfo struct {
	Platform    string               `json:"platform"`               // 设备的平台类型：Windows、Mac、Mobile
	DeviceCode  string               `json:"device_code,omitempty"`  // 设备的唯一标识
	DeviceModel string               `json:"device_model,omitempty"` // 设备型号
	Windows     *ScreenWindowsDevice `json:"windows,omitempty"`      // Windows设备信息，platform为Windows时返回
	Mac         *ScreenMacDevice     `json:"mac,omitempty"`          // Mac设备信息，platform为Mac时返回
	Mobile      *ScreenMobileDevice  `json:"mobile,omitempty"`       // Mobile设备信息，platform为Mobile时返回
}

// ScreenWindowsDevice Windows设备信息
type ScreenWindowsDevice struct {
	MacAddr         []string `json:"mac_addr,omitempty"`         // mac地址列表
	HarddiskUUID    []string `json:"harddisk_uuid,omitempty"`    // 硬盘序列号列表
	MotherboardUUID string   `json:"motherboard_uuid,omitempty"` // 主板uuid
	Domain          string   `json:"domain,omitempty"`           // 域名
	PCName          string   `json:"pc_name,omitempty"`          // 计算机名
}

// ScreenMacDevice Mac设备信息
type ScreenMacDevice struct {
	MacAddr []string `json:"mac_addr,omitempty"` // mac地址列表
	SeqNo   string   `json:"seq_no,omitempty"`   // 序列号
}

// ScreenMobileDevice 移动设备信息
type ScreenMobileDevice struct {
	Type int `json:"type"` // 设备类型：0-未知；1-安卓设备；2-iOS设备；3-iPad设备；4-安卓平板设备；5-鸿蒙设备；6-鸿蒙平板设备
}
