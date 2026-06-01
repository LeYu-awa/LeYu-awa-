package main

import (
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"flag"
	"fmt"
	"os"
	"strings"

	"gorm.io/gorm"
)

type dispatchPreviewRow struct {
	RecordID          int    `gorm:"column:record_id"`
	DispatchNo        string `gorm:"column:dispatch_no"`
	ProductionOrderNo string `gorm:"column:production_order_no"`
	ProcessCode       string `gorm:"column:process_code"`
	StepName          string `gorm:"column:step_name"`
	ProcessParams     string `gorm:"column:process_params"`
}

func main() {
	processCodeFlag := flag.String("process-code", "", "工艺编码，例如 CS999 或 GBFS85100")
	dispatchNoFlag := flag.String("dispatch-no", "", "派工单号，指定后优先按该派工单排查")
	roughnessFlag := flag.String("roughness", "", "粗糙度文字值，例如 光滑/粗糙")
	stepsRawFlag := flag.String("steps", "", "可选，逗号分隔的工序名称；留空则自动覆盖该工艺全部路线工序")
	dispatchLimit := flag.Int("dispatch-limit", 5, "验证输出最近几条派工单")
	inspectOnly := flag.Bool("inspect-only", false, "只读排查，不写入任何粗糙度数据")
	flag.Parse()

	processCode := strings.TrimSpace(*processCodeFlag)
	dispatchNo := strings.TrimSpace(*dispatchNoFlag)
	roughness := strings.TrimSpace(*roughnessFlag)
	stepsRaw := strings.TrimSpace(*stepsRawFlag)

	if *inspectOnly {
		if processCode == "" && dispatchNo == "" {
			fmt.Println("只读排查示例:")
			fmt.Println("  go run ./cmd/test-process-roughness --inspect-only --dispatch-no PG202605-155")
			fmt.Println("  go run ./cmd/test-process-roughness --inspect-only --process-code CS999 --dispatch-limit 10")
			os.Exit(1)
		}
	} else if processCode == "" || roughness == "" {
		fmt.Println("用法示例:")
		fmt.Println("  go run ./cmd/test-process-roughness --process-code CS999 --roughness 粗糙")
		fmt.Println("  go run ./cmd/test-process-roughness --process-code GBFS85100 --roughness 光滑 --steps 研磨,粗抛")
		os.Exit(1)
	}

	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config: %w", err))
	}
	global.Cfg = &cfg
	global.Log = core.InitZap(&cfg.Log)
	defer global.Log.Sync()

	db := core.InitDB(&cfg.Database)
	if *inspectOnly {
		if err := inspectDispatchRoughness(db, processCode, dispatchNo, *dispatchLimit); err != nil {
			panic(err)
		}
		return
	}

	if err := syncProcessRoughness(db, processCode, roughness, parseSteps(stepsRaw)); err != nil {
		panic(err)
	}

	fmt.Printf("已写入工艺 `%s` 的粗糙度为 `%s`\n", processCode, roughness)
	if err := printVerification(db, processCode, *dispatchLimit); err != nil {
		panic(err)
	}
}

func inspectDispatchRoughness(db *gorm.DB, processCode string, dispatchNo string, dispatchLimit int) error {
	rows, err := loadDispatchRows(db, processCode, dispatchNo, dispatchLimit)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		fmt.Println("未查到匹配的派工单记录。")
		return nil
	}

	resolvedCode := strings.TrimSpace(processCode)
	if resolvedCode == "" {
		resolvedCode = strings.TrimSpace(rows[0].ProcessCode)
	}
	processParams, err := loadProcessParamMap(db, resolvedCode)
	if err != nil {
		return err
	}

	fmt.Printf("工艺编码: %s\n", resolvedCode)
	fmt.Printf("基础粗糙度: %s\n", processParams["roughness"])
	fmt.Println("工序级粗糙度:")

	var values []models.ProcessParamValue
	if err := db.Where("process_code = ? AND param_field = ?", resolvedCode, "roughness").Order("step_name asc").Find(&values).Error; err != nil {
		return err
	}
	if len(values) == 0 {
		fmt.Println("  (无 roughness 工序值)")
	} else {
		for _, item := range values {
			fmt.Printf("  %s => %s\n", item.StepName, item.ParamValue)
		}
	}

	fmt.Println("派工单粗糙度解析结果:")
	for _, row := range rows {
		keys := getRoughnessKeys(row.StepName)
		resolved := pickParam(processParams, withStepKeys(row.StepName, keys)...)
		fmt.Printf("  %s | %s | %s | 解析值=%s | task.process_params=%s\n", row.DispatchNo, row.ProductionOrderNo, row.StepName, resolved, row.ProcessParams)
	}
	return nil
}

func loadDispatchRows(db *gorm.DB, processCode string, dispatchNo string, dispatchLimit int) ([]dispatchPreviewRow, error) {
	rows := make([]dispatchPreviewRow, 0)
	baseSQL := `
SELECT dr.record_id, dr.dispatch_no, pt.production_order_no, pt.process_code, pt.step_name, pt.process_params
FROM dispatch_records dr
JOIN process_tasks pt ON pt.task_id = dr.task_id
`
	switch {
	case dispatchNo != "":
		err := db.Raw(baseSQL+`
WHERE dr.dispatch_no = ?
ORDER BY dr.record_id DESC`, dispatchNo).Scan(&rows).Error
		return rows, err
	case processCode != "":
		err := db.Raw(baseSQL+`
WHERE pt.process_code = ?
ORDER BY dr.record_id DESC
LIMIT ?`, processCode, dispatchLimit).Scan(&rows).Error
		return rows, err
	default:
		return rows, nil
	}
}

func parseSteps(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, part := range parts {
		step := strings.TrimSpace(part)
		if step == "" {
			continue
		}
		if _, ok := seen[step]; ok {
			continue
		}
		seen[step] = struct{}{}
		result = append(result, step)
	}
	return result
}

func syncProcessRoughness(db *gorm.DB, processCode string, roughness string, targetSteps []string) error {
	var process models.Process
	if err := db.Where("process_code = ?", processCode).First(&process).Error; err != nil {
		return fmt.Errorf("工艺 `%s` 不存在: %w", processCode, err)
	}

	steps, err := resolveSteps(db, processCode, targetSteps)
	if err != nil {
		return err
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := upsertBaseRoughness(tx, process.ProcessID, roughness); err != nil {
			return err
		}
		for _, step := range steps {
			if err := upsertTemplateRoughness(tx, processCode, step, roughness); err != nil {
				return err
			}
			if err := upsertStepRoughness(tx, processCode, step, roughness); err != nil {
				return err
			}
		}
		return nil
	})
}

func resolveSteps(db *gorm.DB, processCode string, targetSteps []string) ([]string, error) {
	if len(targetSteps) > 0 {
		return targetSteps, nil
	}
	var routes []models.ProcessRoute
	if err := db.Where("process_code = ?", processCode).Order("sequence asc").Find(&routes).Error; err != nil {
		return nil, err
	}
	steps := make([]string, 0, len(routes))
	for _, route := range routes {
		step := strings.TrimSpace(route.StepName)
		if step == "" {
			continue
		}
		steps = append(steps, step)
	}
	if len(steps) == 0 {
		return []string{"研磨", "粗抛", "精抛"}, nil
	}
	return steps, nil
}

func upsertBaseRoughness(tx *gorm.DB, processID int, roughness string) error {
	var param models.ProcessParameter
	err := tx.Where("process_id = ? AND param_name = ?", processID, "roughness").First(&param).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		param = models.ProcessParameter{
			ProcessID:   processID,
			ProcessStep: "custom",
			ParamName:   "roughness",
			ParamValue:  roughness,
		}
		return tx.Create(&param).Error
	}
	return tx.Model(&param).Updates(map[string]any{
		"process_step": "custom",
		"param_value":  roughness,
	}).Error
}

func upsertTemplateRoughness(tx *gorm.DB, processCode string, stepName string, roughness string) error {
	var tpl models.ProcessParamTemplate
	err := tx.Where("process_code = ? AND step_name = ? AND param_field = ?", processCode, stepName, "roughness").First(&tpl).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		tpl = models.ProcessParamTemplate{
			ProcessCode:  processCode,
			StepName:     stepName,
			ParamName:    "粗糙度",
			ParamField:   "roughness",
			ParamType:    "text",
			ParamUnit:    "",
			IsRequired:   false,
			SortOrder:    999,
			DefaultValue: roughness,
			Options:      "",
		}
		return tx.Create(&tpl).Error
	}
	return tx.Model(&tpl).Updates(map[string]any{
		"param_name":    "粗糙度",
		"param_type":    "text",
		"param_unit":    "",
		"default_value": roughness,
	}).Error
}

func upsertStepRoughness(tx *gorm.DB, processCode string, stepName string, roughness string) error {
	var value models.ProcessParamValue
	err := tx.Where("process_code = ? AND step_name = ? AND param_field = ?", processCode, stepName, "roughness").First(&value).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		value = models.ProcessParamValue{
			ProcessCode: processCode,
			StepName:    stepName,
			ParamField:  "roughness",
			ParamValue:  roughness,
			ParamUnit:   "",
		}
		return tx.Create(&value).Error
	}
	return tx.Model(&value).Updates(map[string]any{
		"param_value": roughness,
		"param_unit":  "",
	}).Error
}

func printVerification(db *gorm.DB, processCode string, dispatchLimit int) error {
	processParams, err := loadProcessParamMap(db, processCode)
	if err != nil {
		return err
	}

	fmt.Printf("基础粗糙度: %s\n", processParams["roughness"])

	var rows []dispatchPreviewRow
	query := db.Raw(`
SELECT dr.record_id, dr.dispatch_no, pt.production_order_no, pt.process_code, pt.step_name, pt.process_params
FROM dispatch_records dr
JOIN process_tasks pt ON pt.task_id = dr.task_id
WHERE pt.process_code = ?
ORDER BY dr.record_id DESC
LIMIT ?`, processCode, dispatchLimit)
	if err := query.Scan(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		fmt.Println("最近没有关联该工艺的派工单，可稍后在生产加工单页面直接查看。")
		return nil
	}

	fmt.Println("最近派工单粗糙度解析结果:")
	for _, row := range rows {
		keys := getRoughnessKeys(row.StepName)
		resolved := pickParam(processParams, withStepKeys(row.StepName, keys)...)
		fmt.Printf("  %s | %s | %s | %s\n", row.DispatchNo, row.ProductionOrderNo, row.StepName, resolved)
	}
	return nil
}

func loadProcessParamMap(db *gorm.DB, processCode string) (map[string]string, error) {
	result := map[string]string{}

	var process models.Process
	if err := db.Preload("Parameters").Where("process_code = ?", processCode).First(&process).Error; err != nil {
		return nil, err
	}
	for _, item := range process.Parameters {
		setParamValue(result, item.ParamName, item.ParamValue)
	}

	var values []models.ProcessParamValue
	if err := db.Where("process_code = ?", processCode).Find(&values).Error; err != nil {
		return nil, err
	}
	for _, item := range values {
		setParamValue(result, item.ParamField, item.ParamValue)
		if strings.TrimSpace(item.StepName) != "" {
			setParamValue(result, item.StepName+"_"+item.ParamField, item.ParamValue)
		}
	}

	return result, nil
}

func setParamValue(target map[string]string, key string, value string) {
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if key == "" || value == "" {
		return
	}
	if oldValue := strings.TrimSpace(target[key]); oldValue == "" {
		target[key] = value
		return
	}
	if strings.Contains(value, ".") && !strings.Contains(target[key], ".") {
		target[key] = value
	}
}

func withStepKeys(stepName string, keys []string) []string {
	step := strings.TrimSpace(stepName)
	if step == "" {
		return keys
	}
	result := make([]string, 0, len(keys)*2)
	for _, key := range keys {
		result = append(result, step+"_"+key)
	}
	result = append(result, keys...)
	return result
}

func pickParam(params map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(params[key]); value != "" {
			return value
		}
	}
	return ""
}

func getRoughnessKeys(stepName string) []string {
	step := strings.ToLower(strings.TrimSpace(stepName))
	if strings.Contains(step, "粗抛") || strings.Contains(step, "粗拋") || strings.Contains(step, "rough") {
		return []string{"roughness", "surface_roughness", "粗糙度"}
	}
	if strings.Contains(step, "精抛") || strings.Contains(step, "精拋") || strings.Contains(step, "fine") {
		return []string{"roughness", "surface_roughness", "粗糙度"}
	}
	if strings.Contains(step, "研磨") || strings.Contains(step, "grind") {
		return []string{"roughness", "surface_roughness", "粗糙度"}
	}
	return []string{"roughness", "surface_roughness", "粗糙度"}
}
