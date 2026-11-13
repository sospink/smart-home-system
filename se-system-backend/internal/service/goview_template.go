package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const (
	goviewTemplateWholeHomeOverview = "whole-home-overview"
	goviewTemplateEnvironmentEnergy = "environment-energy"
	goviewTemplateSecurityScene     = "security-scene"
)

type goviewTemplateComponentSpec struct {
	Key          string
	Title        string
	Category     string
	CategoryName string
	Package      string
	ChartKey     string
	ConKey       string
	ChartFrame   string
	Image        string
	SourceCode   string
	Refresh      int
	X            int
	Y            int
	W            int
	H            int
	Z            int
	Option       map[string]any
}

// buildGoviewTemplateContent 负责为 GoView 新建项目生成预设画布 JSON。
func buildGoviewTemplateContent(templateCode string, projectName string) (string, error) {
	templateCode = strings.TrimSpace(templateCode)
	if templateCode == "" {
		return "", nil
	}

	components, err := goviewTemplateComponents(templateCode)
	if err != nil {
		return "", err
	}

	storage := map[string]any{
		"editCanvasConfig": map[string]any{
			"projectName":               strings.TrimSpace(projectName),
			"width":                     1920,
			"height":                    1080,
			"filterShow":                false,
			"hueRotate":                 0,
			"saturate":                  1,
			"contrast":                  1,
			"brightness":                1,
			"opacity":                   1,
			"rotateZ":                   0,
			"rotateX":                   0,
			"rotateY":                   0,
			"skewX":                     0,
			"skewY":                     0,
			"blendMode":                 "normal",
			"background":                "#06101f",
			"backgroundImage":           nil,
			"selectColor":               true,
			"chartThemeColor":           "dark",
			"chartCustomThemeColorInfo": nil,
			"chartThemeSetting":         map[string]any{},
			"vChartThemeName":           "vScreenVolcanoBlue",
			"previewScaleType":          "fit",
		},
		"componentList":       buildGoviewTemplateComponentList(components),
		"requestGlobalConfig": buildGoviewTemplateRequestGlobalConfig(),
	}

	content, err := json.Marshal(storage)
	if err != nil {
		return "", fmt.Errorf("生成 GoView 预设模板 JSON 失败: %w", err)
	}

	return string(content), nil
}

// sanitizeGoviewPlatformDatasets 清理平台数据源组件中持久化的运行期数据，保留布局与样式配置。
func sanitizeGoviewPlatformDatasets(content string) (string, bool) {
	if strings.TrimSpace(content) == "" {
		return content, false
	}

	var storage map[string]any
	if err := json.Unmarshal([]byte(content), &storage); err != nil {
		return content, false
	}

	components, ok := storage["componentList"].([]any)
	if !ok {
		return content, false
	}

	changed := false
	for _, rawComponent := range components {
		component, ok := rawComponent.(map[string]any)
		if !ok {
			continue
		}
		request, ok := component["request"].(map[string]any)
		if !ok {
			continue
		}
		platformSource, ok := request["platformDataSource"].(map[string]any)
		if !ok || platformSource["enabled"] != true || strings.TrimSpace(fmt.Sprint(platformSource["sourceCode"])) == "" {
			continue
		}
		option, ok := component["option"].(map[string]any)
		if !ok {
			continue
		}

		switch dataset := option["dataset"].(type) {
		case []any:
			if len(dataset) > 0 {
				option["dataset"] = []any{}
				changed = true
			}
		case map[string]any:
			source, exists := dataset["source"].([]any)
			if exists && len(source) > 0 {
				dataset["source"] = []any{}
				changed = true
			}
		}
	}

	if !changed {
		return content, false
	}
	sanitizedContent, err := json.Marshal(storage)
	if err != nil {
		return content, false
	}
	return string(sanitizedContent), true
}

// goviewTemplateComponents 负责按模板编码返回组件布局。
func goviewTemplateComponents(templateCode string) ([]goviewTemplateComponentSpec, error) {
	switch templateCode {
	case goviewTemplateWholeHomeOverview:
		return []goviewTemplateComponentSpec{
			newGoviewTemplateTitle("全屋智能运行总览"),
			newGoviewTemplateDecorateLine(),
			newGoviewTemplateFrame(),
			newGoviewTemplateComponent("RoomStatusCabin", 60, 120, 500, 280),
			newGoviewTemplateComponent("DeviceOnlineOverviewCard", 585, 120, 410, 200),
			newGoviewTemplateComponent("DeviceOnlineCapsuleMatrix", 1020, 120, 500, 260),
			newGoviewTemplateComponent("SecurityAlertPulsePanel", 1540, 120, 320, 260),
			newGoviewTemplateComponent("EnvironmentTrendLine", 60, 425, 860, 285),
			newGoviewTemplateComponent("HomeEnergyTrendChart", 960, 425, 860, 285),
			newGoviewTemplateComponent("SceneLinkageTimeline", 60, 740, 860, 280),
			newGoviewTemplateComponent("AlertEventTrendChart", 960, 740, 860, 280),
		}, nil
	case goviewTemplateEnvironmentEnergy:
		return []goviewTemplateComponentSpec{
			newGoviewTemplateTitle("环境与能耗智慧看板"),
			newGoviewTemplateDecorateLine(),
			newGoviewTemplateFrame(),
			newGoviewTemplateComponent("RoomEnvironmentMetricsCard", 60, 120, 500, 250),
			newGoviewTemplateComponent("EnvironmentTrendLine", 590, 120, 820, 300),
			newGoviewTemplateComponent("DeviceTypeDonutChart", 1440, 120, 400, 300),
			newGoviewTemplateComponent("RoomDeviceRankingChart", 60, 450, 540, 285),
			newGoviewTemplateComponent("HomeEnergyTrendChart", 630, 450, 820, 285),
			newGoviewTemplateComponent("DeviceOnlineCapsuleMatrix", 1480, 450, 360, 285),
			newGoviewTemplateComponent("SceneLinkageRecordList", 60, 760, 860, 260),
			newGoviewTemplateComponent("AlertEventTrendChart", 960, 760, 880, 260),
		}, nil
	case goviewTemplateSecurityScene:
		return []goviewTemplateComponentSpec{
			newGoviewTemplateTitle("安防与场景联动指挥屏"),
			newGoviewTemplateDecorateLine(),
			newGoviewTemplateFrame(),
			newGoviewTemplateComponent("SecurityAlertPulsePanel", 60, 120, 540, 270),
			newGoviewTemplateComponent("AlertEventTrendChart", 630, 120, 820, 270),
			newGoviewTemplateComponent("DeviceOnlineCapsuleMatrix", 1480, 120, 360, 270),
			newGoviewTemplateComponent("SceneLinkageTimeline", 60, 420, 680, 600),
			newGoviewTemplateComponent("SceneLinkageRecordList", 780, 420, 520, 280),
			newGoviewTemplateComponent("RoomStatusCabin", 1340, 420, 500, 280),
			newGoviewTemplateComponent("EnvironmentTrendLine", 780, 735, 660, 285),
			newGoviewTemplateComponent("DeviceTypeDonutChart", 1480, 735, 360, 285),
		}, nil
	default:
		return nil, fmt.Errorf("GoView 预设模板不存在")
	}
}

// newGoviewTemplateComponent 负责生成单个智能家居组件的模板配置。
func newGoviewTemplateComponent(key string, x int, y int, w int, h int) goviewTemplateComponentSpec {
	component := goviewSmartHomeComponentCatalog()[key]
	component.X = x
	component.Y = y
	component.W = w
	component.H = h
	component.Z = 20
	if component.Refresh == 0 {
		component.Refresh = 1
	}
	return component
}

// newGoviewTemplateTitle 负责生成大屏顶部主标题组件。
func newGoviewTemplateTitle(title string) goviewTemplateComponentSpec {
	return goviewTemplateComponentSpec{
		Key: "TextGradient", Title: "渐变文字", Category: "Texts", CategoryName: "文本", Package: "Informations",
		ChartKey: "VTextGradient", ConKey: "VCTextGradient", ChartFrame: "naiveUI", Image: "text_gradient.png",
		X: 560, Y: 20, W: 800, H: 56, Z: 100,
		Option: map[string]any{
			"dataset": title,
			"size":    34,
			"gradient": map[string]any{
				"from": "#DDF7FFFF",
				"to":   "#4EE7FFFF",
				"deg":  90,
			},
		},
	}
}

// newGoviewTemplateDecorateLine 负责生成大屏标题下方的科技感装饰线。
func newGoviewTemplateDecorateLine() goviewTemplateComponentSpec {
	return goviewTemplateComponentSpec{
		Key: "Decorates05", Title: "装饰-05", Category: "Decorates", CategoryName: "装饰", Package: "Decorates",
		ChartKey: "VDecorates05", ConKey: "VCDecorates05", ChartFrame: "static", Image: "decorates05.png",
		X: 420, Y: 76, W: 1080, H: 28, Z: 90,
		Option: map[string]any{
			"colors": []any{"#4EE7FF", "#4EE7FF4D"},
			"dur":    3,
		},
	}
}

// newGoviewTemplateFrame 负责生成大屏外层边框，增强正式展示感。
func newGoviewTemplateFrame() goviewTemplateComponentSpec {
	return goviewTemplateComponentSpec{
		Key: "Border11", Title: "边框-11", Category: "Borders", CategoryName: "边框", Package: "Decorates",
		ChartKey: "VBorder11", ConKey: "VCBorder11", ChartFrame: "static", Image: "border11.png",
		X: 24, Y: 96, W: 1872, H: 950, Z: 1,
		Option: map[string]any{
			"colors":          []any{"#2CEBFF", "#2CEBFF66"},
			"backgroundColor": "#00000000",
		},
	}
}

// buildGoviewTemplateComponentList 负责把模板组件转换成 GoView 可加载的组件 JSON。
func buildGoviewTemplateComponentList(components []goviewTemplateComponentSpec) []map[string]any {
	list := make([]map[string]any, 0, len(components))
	for index, component := range components {
		zIndex := component.Z
		if zIndex == 0 {
			zIndex = index + 10
		}
		list = append(list, map[string]any{
			"id":      uuid.NewString(),
			"isGroup": false,
			"key":     component.Key,
			"chartConfig": map[string]any{
				"key":          component.Key,
				"chartKey":     component.ChartKey,
				"conKey":       component.ConKey,
				"title":        component.Title,
				"category":     component.Category,
				"categoryName": component.CategoryName,
				"package":      normalizeGoviewTemplatePackage(component.Package),
				"chartFrame":   component.ChartFrame,
				"image":        component.Image,
			},
			"attr": map[string]any{
				"x":       component.X,
				"y":       component.Y,
				"w":       component.W,
				"h":       component.H,
				"offsetX": 0,
				"offsetY": 0,
				"zIndex":  zIndex,
			},
			"styles": map[string]any{
				"filterShow": false,
				"hueRotate":  0,
				"saturate":   1,
				"contrast":   1,
				"brightness": 1,
				"opacity":    1,
				"rotateZ":    0,
				"rotateX":    0,
				"rotateY":    0,
				"skewX":      0,
				"skewY":      0,
				"blendMode":  "normal",
				"animations": []any{},
			},
			"preview": map[string]any{
				"overFlowHidden": false,
			},
			"status": map[string]any{
				"lock": false,
				"hide": false,
			},
			"filter": nil,
			"events": map[string]any{
				"baseEvent":      map[string]any{},
				"advancedEvents": map[string]any{},
				"interactEvents": []any{},
			},
			"request": buildGoviewTemplateRequest(component.SourceCode, component.Refresh),
			"option":  component.Option,
		})
	}
	return list
}

// normalizeGoviewTemplatePackage 负责补齐旧智能家居组件的默认包名。
func normalizeGoviewTemplatePackage(packageName string) string {
	packageName = strings.TrimSpace(packageName)
	if packageName == "" {
		return "SmartHome"
	}
	return packageName
}

// buildGoviewTemplateRequest 负责为模板组件预置主平台托管数据源。
func buildGoviewTemplateRequest(sourceCode string, refresh int) map[string]any {
	if strings.TrimSpace(sourceCode) == "" {
		return map[string]any{
			"requestDataType":       0,
			"requestHttpType":       "get",
			"requestUrl":            "",
			"requestInterval":       nil,
			"requestIntervalUnit":   "second",
			"requestContentType":    0,
			"requestParamsBodyType": "none",
			"requestSQLContent":     map[string]any{"sql": "select * from  where"},
			"requestParams": map[string]any{
				"Body": map[string]any{
					"form-data":             map[string]any{},
					"x-www-form-urlencoded": map[string]any{},
					"json":                  "",
					"xml":                   "",
				},
				"Header": map[string]any{},
				"Params": map[string]any{},
			},
			"platformDataSource": map[string]any{
				"enabled":         false,
				"sourceCode":      "",
				"params":          map[string]any{},
				"mapping":         "",
				"refreshInterval": nil,
			},
		}
	}

	return map[string]any{
		"requestDataType":       1,
		"requestHttpType":       "post",
		"requestUrl":            "",
		"requestInterval":       refresh,
		"requestIntervalUnit":   "second",
		"requestContentType":    0,
		"requestParamsBodyType": "none",
		"requestSQLContent": map[string]any{
			"sql": "select * from  where",
		},
		"requestParams": map[string]any{
			"Body": map[string]any{
				"form-data":             map[string]any{},
				"x-www-form-urlencoded": map[string]any{},
				"json":                  "",
				"xml":                   "",
			},
			"Header": map[string]any{},
			"Params": map[string]any{},
		},
		"platformDataSource": map[string]any{
			"enabled":         true,
			"sourceCode":      sourceCode,
			"params":          map[string]any{"page": 1, "pageSize": 50, "sourceScope": "real"},
			"mapping":         "",
			"refreshInterval": refresh,
		},
	}
}

// buildGoviewTemplateRequestGlobalConfig 负责生成 GoView 全局请求默认配置。
func buildGoviewTemplateRequestGlobalConfig() map[string]any {
	return map[string]any{
		"requestDataPond":     []any{},
		"requestOriginUrl":    "",
		"requestInterval":     1,
		"requestIntervalUnit": "second",
		"requestParams": map[string]any{
			"Body": map[string]any{
				"form-data":             map[string]any{},
				"x-www-form-urlencoded": map[string]any{},
				"json":                  "",
				"xml":                   "",
			},
			"Header": map[string]any{},
			"Params": map[string]any{},
		},
	}
}

// goviewSmartHomeComponentCatalog 负责集中维护模板可用的智能家居组件元信息。
func goviewSmartHomeComponentCatalog() map[string]goviewTemplateComponentSpec {
	return map[string]goviewTemplateComponentSpec{
		"DeviceOnlineOverviewCard": {
			Key: "DeviceOnlineOverviewCard", Title: "设备在线总览卡", Category: "Overview", CategoryName: "家庭总览",
			ChartKey: "SHDeviceOnlineOverviewCard", ConKey: "CSHDeviceOnlineOverviewCard", ChartFrame: "common", Image: "number.png",
			SourceCode: "devices-status-overview", Refresh: 1, Option: goviewOptionDeviceOnlineOverview(),
		},
		"RoomEnvironmentMetricsCard": {
			Key: "RoomEnvironmentMetricsCard", Title: "房间环境指标卡", Category: "Overview", CategoryName: "家庭总览",
			ChartKey: "SHRoomEnvironmentMetricsCard", ConKey: "CSHRoomEnvironmentMetricsCard", ChartFrame: "common", Image: "number.png",
			SourceCode: "environment-trend", Refresh: 1, Option: goviewOptionRoomEnvironment(),
		},
		"DeviceOnlineCapsuleMatrix": {
			Key: "DeviceOnlineCapsuleMatrix", Title: "设备在线率胶囊矩阵", Category: "Overview", CategoryName: "家庭总览",
			ChartKey: "SHDeviceOnlineCapsuleMatrix", ConKey: "CSHDeviceOnlineCapsuleMatrix", ChartFrame: "common", Image: "smart-home-capsule-matrix.svg",
			SourceCode: "devices-status-overview", Refresh: 1, Option: goviewOptionDeviceOnlineCapsule(),
		},
		"EnvironmentTrendLine": {
			Key: "EnvironmentTrendLine", Title: "环境趋势折线图", Category: "Environment", CategoryName: "环境监测",
			ChartKey: "SHEnvironmentTrendLine", ConKey: "CSHEnvironmentTrendLine", ChartFrame: "echarts", Image: "line_gradient.png",
			SourceCode: "environment-trend", Refresh: 1, Option: goviewOptionTrendLine("环境趋势", "温度 / 湿度 / PM2.5 最近 7 个时间点"),
		},
		"RoomStatusCabin": {
			Key: "RoomStatusCabin", Title: "房间状态舱", Category: "Environment", CategoryName: "环境监测",
			ChartKey: "SHRoomStatusCabin", ConKey: "CSHRoomStatusCabin", ChartFrame: "common", Image: "smart-home-room-cabin.svg",
			SourceCode: "devices-status-overview", Refresh: 1, Option: goviewOptionRoomStatusCabin(),
		},
		"RoomDeviceRankingChart": {
			Key: "RoomDeviceRankingChart", Title: "房间设备排行图", Category: "Environment", CategoryName: "环境监测",
			ChartKey: "SHRoomDeviceRankingChart", ConKey: "CSHRoomDeviceRankingChart", ChartFrame: "echarts", Image: "bar_x.png",
			SourceCode: "devices-status-overview", Refresh: 1, Option: goviewOptionRankingBar(),
		},
		"HomeEnergyTrendChart": {
			Key: "HomeEnergyTrendChart", Title: "家庭能耗趋势图", Category: "Energy", CategoryName: "能源管理",
			ChartKey: "SHHomeEnergyTrendChart", ConKey: "CSHHomeEnergyTrendChart", ChartFrame: "echarts", Image: "line_gradient.png",
			SourceCode: "energy-analytics", Refresh: 1, Option: goviewOptionEnergyLine(),
		},
		"DeviceTypeDonutChart": {
			Key: "DeviceTypeDonutChart", Title: "设备类型占比环图", Category: "Energy", CategoryName: "能源管理",
			ChartKey: "SHDeviceTypeDonutChart", ConKey: "CSHDeviceTypeDonutChart", ChartFrame: "echarts", Image: "pie_doughnut.png",
			SourceCode: "devices-status-overview", Refresh: 1, Option: goviewOptionDeviceTypeDonut(),
		},
		"AlertEventTrendChart": {
			Key: "AlertEventTrendChart", Title: "告警事件趋势图", Category: "Alerts", CategoryName: "告警联动",
			ChartKey: "SHAlertEventTrendChart", ConKey: "CSHAlertEventTrendChart", ChartFrame: "echarts", Image: "bar_stack.png",
			SourceCode: "alert-events", Refresh: 1, Option: goviewOptionAlertBar(),
		},
		"SecurityAlertPulsePanel": {
			Key: "SecurityAlertPulsePanel", Title: "安防告警脉冲面板", Category: "Alerts", CategoryName: "告警联动",
			ChartKey: "SHSecurityAlertPulsePanel", ConKey: "CSHSecurityAlertPulsePanel", ChartFrame: "common", Image: "smart-home-alert-pulse.svg",
			SourceCode: "alert-events", Refresh: 1, Option: goviewOptionSecurityPulse(),
		},
		"SceneLinkageRecordList": {
			Key: "SceneLinkageRecordList", Title: "场景联动记录列表", Category: "Alerts", CategoryName: "告警联动",
			ChartKey: "SHSceneLinkageRecordList", ConKey: "CSHSceneLinkageRecordList", ChartFrame: "common", Image: "table_list.png",
			SourceCode: "scene-linkage", Refresh: 1, Option: goviewOptionSceneRecordList(),
		},
		"SceneLinkageTimeline": {
			Key: "SceneLinkageTimeline", Title: "场景联动时间轴", Category: "Alerts", CategoryName: "告警联动",
			ChartKey: "SHSceneLinkageTimeline", ConKey: "CSHSceneLinkageTimeline", ChartFrame: "common", Image: "smart-home-scene-timeline.svg",
			SourceCode: "scene-linkage", Refresh: 1, Option: goviewOptionSceneTimeline(),
		},
	}
}

// goviewOptionDeviceOnlineOverview 负责提供设备在线总览组件的空态结构。
func goviewOptionDeviceOnlineOverview() map[string]any {
	return map[string]any{"title": "设备最近同步总览", "subtitle": "正在读取平台状态快照", "dataset": []any{}}
}

// goviewOptionRoomEnvironment 负责提供房间环境指标组件的空态结构。
func goviewOptionRoomEnvironment() map[string]any {
	return map[string]any{"title": "房间环境指标", "subtitle": "当前暂无已采集环境数据", "dataset": []any{}}
}

// goviewOptionDeviceOnlineCapsule 负责提供设备在线率矩阵组件的空态结构。
func goviewOptionDeviceOnlineCapsule() map[string]any {
	return map[string]any{"title": "设备在线率矩阵", "subtitle": "正在读取平台数据", "dataset": []any{}}
}

// goviewOptionRoomStatusCabin 负责提供房间状态舱组件的空态结构。
func goviewOptionRoomStatusCabin() map[string]any {
	return map[string]any{"title": "房间状态舱", "subtitle": "正在读取平台数据", "dataset": []any{}}
}

// goviewOptionSecurityPulse 负责提供安防告警脉冲面板的空态结构。
func goviewOptionSecurityPulse() map[string]any {
	return map[string]any{"title": "安防告警态势", "subtitle": "当前没有活动告警记录", "dataset": []any{}}
}

// goviewOptionSceneTimeline 负责提供场景联动时间轴组件的空态结构。
func goviewOptionSceneTimeline() map[string]any {
	return map[string]any{"title": "场景联动时间轴", "subtitle": "当前没有场景执行记录", "dataset": []any{}}
}

// goviewOptionSceneRecordList 负责提供场景联动记录组件的空态结构。
func goviewOptionSceneRecordList() map[string]any {
	return map[string]any{"title": "场景联动记录", "subtitle": "当前没有场景执行记录", "dataset": []any{}}
}

// goviewOptionTrendLine 负责生成环境趋势类折线图的基础 ECharts 配置。
func goviewOptionTrendLine(title string, subtitle string) map[string]any {
	return map[string]any{
		"title":   map[string]any{"text": title, "subtext": subtitle, "left": "center", "top": 8},
		"tooltip": map[string]any{"show": true, "trigger": "axis"},
		"legend":  map[string]any{"show": false, "bottom": 0},
		"grid":    map[string]any{"top": 62, "left": 44, "right": 18, "bottom": 46},
		"xAxis":   map[string]any{"type": "category"},
		"yAxis":   map[string]any{"type": "value"},
		"dataset": map[string]any{"dimensions": []any{"时间", "指标值"}, "source": []any{}},
		"series": []any{
			map[string]any{"type": "line", "name": "温度", "smooth": true},
			map[string]any{"type": "line", "name": "湿度", "smooth": true},
			map[string]any{"type": "line", "name": "PM2.5", "smooth": true},
		},
	}
}

// goviewOptionEnergyLine 负责生成家庭能耗趋势图的基础 ECharts 配置。
func goviewOptionEnergyLine() map[string]any {
	option := goviewOptionTrendLine("家庭能耗趋势", "最近 7 天用电与峰谷时段对比")
	option["dataset"] = map[string]any{"dimensions": []any{"时间", "能耗"}, "source": []any{}}
	option["series"] = []any{
		map[string]any{"type": "line", "name": "总用电", "smooth": true},
		map[string]any{"type": "line", "name": "峰时用电", "smooth": true},
		map[string]any{"type": "line", "name": "谷时用电", "smooth": true},
	}
	return option
}

// goviewOptionRankingBar 负责生成房间设备排行图的基础 ECharts 配置。
func goviewOptionRankingBar() map[string]any {
	return map[string]any{
		"title":   map[string]any{"text": "房间设备排行", "subtext": "按房间统计设备数量", "left": "center", "top": 8},
		"tooltip": map[string]any{"show": true, "trigger": "axis"},
		"grid":    map[string]any{"top": 62, "left": 44, "right": 18, "bottom": 36},
		"xAxis":   map[string]any{"type": "value"},
		"yAxis":   map[string]any{"type": "category"},
		"dataset": map[string]any{"dimensions": []any{"房间", "设备数"}, "source": []any{}},
		"series":  []any{map[string]any{"type": "bar", "name": "设备数"}},
	}
}

// goviewOptionDeviceTypeDonut 负责生成设备类型占比环图的基础 ECharts 配置。
func goviewOptionDeviceTypeDonut() map[string]any {
	return map[string]any{
		"title":   map[string]any{"text": "设备类型占比", "subtext": "照明 / 环境 / 安防 / 家电 / 网关", "left": "center", "top": 8},
		"tooltip": map[string]any{"show": true, "trigger": "item"},
		"legend":  map[string]any{"show": false, "bottom": 0},
		"dataset": map[string]any{"dimensions": []any{"类型", "数量"}, "source": []any{}},
		"series":  []any{map[string]any{"type": "pie", "radius": []any{"42%", "66%"}, "center": []any{"50%", "58%"}, "encode": map[string]any{"itemName": "类型", "value": "数量"}}},
	}
}

// goviewOptionAlertBar 负责生成告警事件趋势图的基础 ECharts 配置。
func goviewOptionAlertBar() map[string]any {
	return map[string]any{
		"title":   map[string]any{"text": "告警事件趋势", "subtext": "最近 7 天安防与异常联动概览", "left": "center", "top": 8},
		"tooltip": map[string]any{"show": true, "trigger": "axis"},
		"legend":  map[string]any{"show": false, "bottom": 0},
		"grid":    map[string]any{"top": 62, "left": 44, "right": 18, "bottom": 46},
		"xAxis":   map[string]any{"type": "category"},
		"yAxis":   map[string]any{"type": "value"},
		"dataset": map[string]any{"dimensions": []any{"时间", "告警数"}, "source": []any{}},
		"series": []any{
			map[string]any{"type": "bar", "name": "烟雾告警", "stack": "告警"},
			map[string]any{"type": "bar", "name": "门磁异常", "stack": "告警"},
			map[string]any{"type": "bar", "name": "漏水告警", "stack": "告警"},
			map[string]any{"type": "bar", "name": "离线设备", "stack": "告警"},
		},
	}
}
