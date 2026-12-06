package client

import (
	"fmt"
	"net/url"
	"strconv"
)

// BuildQuery 构建查询参数，按 key, value 交替传入：
//
//	client.BuildQuery("userid", userID, "fetch_child", fetchChild)
//
// 值类型支持 string、bool（true→"1"，false→"0"）、int/int32/int64/uint/uint32/uint64，
// 其余类型用 fmt.Sprintf("%v") 转换。key 数量必须与 value 成对。
func BuildQuery(keysAndValues ...any) url.Values {
	q := make(url.Values, len(keysAndValues)/2)
	for i := 0; i+1 < len(keysAndValues); i += 2 {
		key := fmt.Sprintf("%v", keysAndValues[i])
		q.Set(key, valueToString(keysAndValues[i+1]))
	}
	return q
}

func valueToString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case bool:
		if val {
			return "1"
		}
		return "0"
	case int:
		return strconv.Itoa(val)
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	default:
		return fmt.Sprintf("%v", val)
	}
}
