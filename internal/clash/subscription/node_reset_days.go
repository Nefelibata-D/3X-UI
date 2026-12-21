package subscription

import (
	"encoding/json"

	"github.com/mhsanaei/3x-ui/v3/internal/clash/allocation"
)

const NodeResetDaysCommentPrefix = "# x-node-reset-days: "

// NodeResetDaysComment returns a single-line YAML header comment carrying per-proxy
// monthly reset days when the subscription binding explicitly enables it.
func NodeResetDaysComment(binding *SubscriptionBinding, config map[string]any, nodeKeys map[string]string) string {
	if binding == nil || !binding.EmitNodeResetDays || config == nil || len(nodeKeys) == 0 {
		return ""
	}
	rows, err := allocation.ListNodeWeights()
	if err != nil || len(rows) == 0 {
		return ""
	}
	dayByNode := make(map[string]int, len(rows))
	for _, row := range rows {
		if row.ResetSchedule.Disabled {
			continue
		}
		day := row.ResetSchedule.Day
		if day <= 0 {
			day = 1
		} else if day > 28 {
			day = 28
		}
		dayByNode[row.NodeKey] = day
	}
	if len(dayByNode) == 0 {
		return ""
	}

	rawProxies, ok := config["proxies"].([]map[string]any)
	if !ok {
		return ""
	}
	result := make(map[string]int)
	for _, proxy := range rawProxies {
		name, _ := proxy["name"].(string)
		if name == "" {
			continue
		}
		nodeKey, ok := nodeKeys[name]
		if !ok {
			continue
		}
		if day, ok := dayByNode[nodeKey]; ok {
			result[name] = day
		}
	}
	if len(result) == 0 {
		return ""
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return NodeResetDaysCommentPrefix + string(encoded) + "\n"
}
