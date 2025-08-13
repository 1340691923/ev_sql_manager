package api

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/1340691923/eve-plugin-sdk-go/ev_api"
	"github.com/1340691923/eve-plugin-sdk-go/util"
	"github.com/davecgh/go-spew/spew"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/xuri/excelize/v2"
)

type SqlQueryController struct {
	BaseController
}

// 常量定义
const (
	tmFmtWithMS = "2006-01-02 15:04:05.000"
	tmFmtZero   = "0000-00-00 00:00:00"
	nullStr     = "NULL"
)

var (
	numericPlaceholderRe = regexp.MustCompile(`\$\d+`)
	convertibleTypes     = []reflect.Type{
		reflect.TypeOf(time.Time{}),
		reflect.TypeOf(time.Duration(0)),
	}
)

func NewSqlQueryController() *SqlQueryController {
	return &SqlQueryController{}
}

type QueryRequest struct {
	Database     string          `json:"database"`
	Table        string          `json:"table"`
	DataSourceId int             `json:"dataSourceId"`
	Filter       AnalysisFilter  `json:"filter"`
	Sorts        []SortCondition `json:"sorts"`
	Fields       []string        `json:"fields"`
	Page         *int            `json:"page"`
	PageSize     *int            `json:"pageSize"`
}

type SortCondition struct {
	Column string `json:"column"`
	Order  string `json:"order"`
}

type UpdateRequest struct {
	Database     string        `json:"database"`
	Table        string        `json:"table"`
	DataSourceId int           `json:"dataSourceId"`
	Sql          string        `json:"sql"`
	Params       []interface{} `json:"params"`
}

type PreviewRequest struct {
	Database     string          `json:"database"`
	Table        string          `json:"table"`
	DataSourceId int             `json:"dataSourceId"`
	Filter       AnalysisFilter  `json:"filter"`
	Sorts        []SortCondition `json:"sorts"`
	Fields       []string        `json:"fields"`
	Page         *int            `json:"page"`
	PageSize     *int            `json:"pageSize"`
}

type PreviewUpdateRequest struct {
	Database     string      `json:"database"`
	Table        string      `json:"table"`
	DataSourceId int         `json:"dataSourceId"`
	Column       string      `json:"column"`
	NewValue     interface{} `json:"newValue"`
	Id           interface{} `json:"id"`
}

// GetWhereSql 构建WHERE子句
func GetWhereSql(filter AnalysisFilter) (string, []interface{}, []string, error) {
	if len(filter.Filts) == 0 {
		return "", []interface{}{}, []string{}, nil
	}

	var conditions []string
	var args []interface{}
	var columns []string

	for _, filt := range filter.Filts {
		if filt.FilterType == "SIMPLE" {
			condition, arg, err := buildSimpleCondition(filt)
			if err != nil {
				return "", nil, nil, err
			}
			if condition != "" {
				conditions = append(conditions, condition)
				args = append(args, arg...)
				columns = append(columns, filt.ColumnName)
			}
		} else if filt.FilterType == "COMPOUND" {
			condition, arg, cols, err := GetWhereSql(AnalysisFilter{
				Relation: filt.Relation,
				Filts:    filt.Filts,
			})
			if err != nil {
				return "", nil, nil, err
			}
			if condition != "" {
				conditions = append(conditions, fmt.Sprintf("(%s)", condition))
				args = append(args, arg...)
				columns = append(columns, cols...)
			}
		}
	}

	if len(conditions) == 0 {
		return "", []interface{}{}, []string{}, nil
	}

	relation := "AND"
	if filter.Relation == "或" {
		relation = "OR"
	}

	return strings.Join(conditions, fmt.Sprintf(" %s ", relation)), args, columns, nil
}

// buildSimpleCondition 构建简单条件
func buildSimpleCondition(filt Filter) (string, []interface{}, error) {
	if filt.ColumnName == "" {
		return "", nil, nil
	}

	var condition string
	var args []interface{}

	switch filt.Comparator {
	case "eq":
		condition = fmt.Sprintf("%s = ?", filt.ColumnName)
		args = append(args, filt.Ftv)
	case "neq":
		condition = fmt.Sprintf("%s != ?", filt.ColumnName)
		args = append(args, filt.Ftv)
	case "gt":
		condition = fmt.Sprintf("%s > ?", filt.ColumnName)
		args = append(args, filt.Ftv)
	case "gte":
		condition = fmt.Sprintf("%s >= ?", filt.ColumnName)
		args = append(args, filt.Ftv)
	case "lt":
		condition = fmt.Sprintf("%s < ?", filt.ColumnName)
		args = append(args, filt.Ftv)
	case "lte":
		condition = fmt.Sprintf("%s <= ?", filt.ColumnName)
		args = append(args, filt.Ftv)
	case "like":
		condition = fmt.Sprintf("%s LIKE ?", filt.ColumnName)
		args = append(args, "%"+fmt.Sprintf("%v", filt.Ftv)+"%")
	case "likeStart":
		condition = fmt.Sprintf("%s LIKE ?", filt.ColumnName)
		args = append(args, fmt.Sprintf("%v", filt.Ftv)+"%")
	case "likeEnd":
		condition = fmt.Sprintf("%s LIKE ?", filt.ColumnName)
		args = append(args, "%"+fmt.Sprintf("%v", filt.Ftv))
	case "isNull":
		condition = fmt.Sprintf("%s IS NULL", filt.ColumnName)
	case "isNotNull":
		condition = fmt.Sprintf("%s IS NOT NULL", filt.ColumnName)
	case "in":
		// 处理包含操作符，ftv应该是数组
		if inValues, ok := filt.Ftv.([]interface{}); ok && len(inValues) > 0 {
			placeholders := make([]string, len(inValues))
			for i := range inValues {
				placeholders[i] = "?"
			}
			condition = fmt.Sprintf("%s IN (%s)", filt.ColumnName, strings.Join(placeholders, ","))
			args = append(args, inValues...)
		} else {
			// 如果没有值，返回永远为假的条件
			condition = "1=0"
		}
	case "range":
		if rangeValues, ok := filt.Ftv.([]interface{}); ok && len(rangeValues) >= 2 {
			condition = fmt.Sprintf("%s BETWEEN ? AND ?", filt.ColumnName)
			args = append(args, rangeValues[0], rangeValues[1])
		}
	case "datetime":
		if datetimeValues, ok := filt.Ftv.([]interface{}); ok && len(datetimeValues) >= 2 {
			condition = fmt.Sprintf("%s BETWEEN ? AND ?", filt.ColumnName)
			args = append(args, datetimeValues[0], datetimeValues[1])
		}
	default:
		return "", nil, fmt.Errorf("不支持的操作符: %s", filt.Comparator)
	}

	return condition, args, nil
}

// GetTableColumns 获取表字段信息
func (this *SqlQueryController) GetTableColumns(c *gin.Context) {
	database := c.Query("database")
	table := c.Query("table")
	dataSourceId := c.Query("dataSourceId")

	// 转换数据源ID为整数
	dsID, err := strconv.Atoi(dataSourceId)
	if err != nil {
		this.Error(c, errors.New("无效的数据源ID"))
		return
	}

	// 创建API实例
	api := ev_api.NewEvWrapApi(dsID, util.GetEvUserID(c))

	// 获取表结构信息，包含更多字段信息
	_, result, err := api.MysqlSelectSql(c, database,
		`SELECT 
			COLUMN_NAME as name, 
			DATA_TYPE as type, 
			COLUMN_TYPE as fullType,
			COLUMN_COMMENT as comment,
			IS_NULLABLE as isNullable,
			COLUMN_DEFAULT as defaultValue,
			COLUMN_KEY as columnKey,
			EXTRA as extra
		FROM INFORMATION_SCHEMA.COLUMNS 
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION`,
		database, table)

	if err != nil {
		this.Error(c, err)
		return
	}

	this.Success(c, "获取表字段信息成功", result)
}

// ExecuteQuery 执行查询
func (this *SqlQueryController) ExecuteQuery(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		this.Error(c, err)
		return
	}

	// 创建API实例
	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(c))

	// 构建字段选择
	var fields string
	if len(req.Fields) > 0 {
		fields = strings.Join(req.Fields, ", ")
	} else {
		fields = "*"
	}

	// 构建基础SQL：SELECT 字段 FROM 表名
	sql := fmt.Sprintf("SELECT %s FROM %s", fields, req.Table)

	// 构建WHERE条件
	whereSql, args, _, err := GetWhereSql(req.Filter)
	if err != nil {
		this.Error(c, err)
		return
	}

	// 先查询总记录数
	countSql := fmt.Sprintf("SELECT COUNT(*) as total FROM %s", req.Table)
	if whereSql != "" {
		countSql += " WHERE " + whereSql
	}

	countResult, err := api.MysqlFirstSql(c, req.Database, countSql, args...)
	if err != nil {
		this.Error(c, err)
		return
	}

	spew.Dump(countResult)

	total := cast.ToInt(countResult["total"])

	// 如果有WHERE条件，添加到SQL中
	if whereSql != "" {
		sql += " WHERE " + whereSql
	}

	// 添加排序
	if len(req.Sorts) > 0 {
		sql += " ORDER BY "
		for i, sort := range req.Sorts {
			if i > 0 {
				sql += ", "
			}
			sql += sort.Column + " " + sort.Order
		}
	}

	// 添加分页
	if req.Page != nil && req.PageSize != nil {
		offset := (*req.Page - 1) * *req.PageSize
		sql += fmt.Sprintf(" LIMIT %d OFFSET %d", *req.PageSize, offset)
	}

	// 执行查询
	columns, data, err := api.MysqlSelectSql(c, req.Database, sql, args...)
	if err != nil {
		this.Error(c, err)
		return
	}

	// 构建响应数据
	responseData := map[string]interface{}{
		"data":  data,
		"total": total,
		"cols":  columns,
	}

	this.Success(c, "查询成功", responseData)
}

// ExportData 导出数据
func (this *SqlQueryController) ExportData(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		this.Error(c, err)
		return
	}

	// 创建API实例
	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(c))

	// 构建字段选择
	var fields string
	if len(req.Fields) > 0 {
		fields = strings.Join(req.Fields, ", ")
	} else {
		fields = "*"
	}

	// 构建基础SQL：SELECT 字段 FROM 表名
	sql := fmt.Sprintf("SELECT %s FROM %s", fields, req.Table)

	// 构建WHERE条件
	whereSql, args, cols, err := GetWhereSql(req.Filter)
	if err != nil {
		this.Error(c, err)
		return
	}

	// 如果有WHERE条件，添加到SQL中
	if whereSql != "" {
		sql += " WHERE " + whereSql
	}

	// 添加排序
	if len(req.Sorts) > 0 {
		sql += " ORDER BY "
		for i, sort := range req.Sorts {
			if i > 0 {
				sql += ", "
			}
			sql += sort.Column + " " + sort.Order
		}
	}

	// 执行查询
	_, data, err := api.MysqlSelectSql(c, req.Database, sql, args...)
	if err != nil {
		this.Error(c, err)
		return
	}

	// 创建Excel文件
	f := excelize.NewFile()
	defer f.Close()

	// 写入表头
	for i, col := range cols {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, col)
	}

	// 写入数据
	for i, row := range data {
		for j, col := range cols {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			f.SetCellValue("Sheet1", cell, row[col])
		}
	}

	// 设置响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=export.xlsx")

	// 写入响应
	if err := f.Write(c.Writer); err != nil {
		this.Error(c, err)
		return
	}
}

// ExecuteUpdate 执行更新
func (this *SqlQueryController) ExecuteUpdate(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		this.Error(c, err)
		return
	}

	// 创建API实例
	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(c))

	// 执行UPDATE语句
	_, err := api.MysqlExecSql(c, req.Database, req.Sql, req.Params...)
	if err != nil {
		this.Error(c, err)
		return
	}

	this.Success(c, "更新成功", nil)
}

// ExplainSQL 将带?的SQL转换为字符串SQL
func ExplainSQL(sql string, numericPlaceholder *regexp.Regexp, escaper string, avars ...interface{}) string {
	var (
		convertParams func(interface{}, int)
		vars          = make([]string, len(avars))
	)
	convertParams = func(v interface{}, idx int) {
		switch v := v.(type) {
		case bool:
			vars[idx] = strconv.FormatBool(v)
		case time.Time:
			if v.IsZero() {
				vars[idx] = escaper + tmFmtZero + escaper
			} else {
				vars[idx] = escaper + v.Format(tmFmtWithMS) + escaper
			}
		case *time.Time:
			if v != nil {
				if v.IsZero() {
					vars[idx] = escaper + tmFmtZero + escaper
				} else {
					vars[idx] = escaper + v.Format(tmFmtWithMS) + escaper
				}
			} else {
				vars[idx] = nullStr
			}
		case driver.Valuer:
			reflectValue := reflect.ValueOf(v)
			if v != nil && reflectValue.IsValid() && ((reflectValue.Kind() == reflect.Ptr && !reflectValue.IsNil()) || reflectValue.Kind() != reflect.Ptr) {
				r, _ := v.Value()
				convertParams(r, idx)
			} else {
				vars[idx] = nullStr
			}
		case fmt.Stringer:
			reflectValue := reflect.ValueOf(v)
			switch reflectValue.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				vars[idx] = fmt.Sprintf("%d", reflectValue.Interface())
			case reflect.Float32, reflect.Float64:
				vars[idx] = fmt.Sprintf("%.6f", reflectValue.Interface())
			case reflect.Bool:
				vars[idx] = fmt.Sprintf("%t", reflectValue.Interface())
			case reflect.String:
				vars[idx] = escaper + strings.ReplaceAll(fmt.Sprintf("%v", v), escaper, "\\"+escaper) + escaper
			default:
				if v != nil && reflectValue.IsValid() && ((reflectValue.Kind() == reflect.Ptr && !reflectValue.IsNil()) || reflectValue.Kind() != reflect.Ptr) {
					vars[idx] = escaper + strings.ReplaceAll(fmt.Sprintf("%v", v), escaper, "\\"+escaper) + escaper
				} else {
					vars[idx] = nullStr
				}
			}
		case []byte:
			if s := string(v); isPrintable(s) {
				vars[idx] = escaper + strings.ReplaceAll(s, escaper, "\\"+escaper) + escaper
			} else {
				vars[idx] = escaper + "<binary>" + escaper
			}
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			vars[idx] = fmt.Sprintf("%v", v)
		case float64, float32:
			vars[idx] = fmt.Sprintf("%.6f", v)
		case string:
			vars[idx] = escaper + strings.ReplaceAll(v, escaper, "\\"+escaper) + escaper
		default:
			rv := reflect.ValueOf(v)
			if v == nil || !rv.IsValid() || rv.Kind() == reflect.Ptr && rv.IsNil() {
				vars[idx] = nullStr
			} else if valuer, ok := v.(driver.Valuer); ok {
				v, _ = valuer.Value()
				convertParams(v, idx)
			} else if rv.Kind() == reflect.Ptr && !rv.IsZero() {
				convertParams(reflect.Indirect(rv).Interface(), idx)
			} else {
				for _, t := range convertibleTypes {
					if rv.Type().ConvertibleTo(t) {
						convertParams(rv.Convert(t).Interface(), idx)
						return
					}
				}
				vars[idx] = escaper + strings.ReplaceAll(fmt.Sprint(v), escaper, "\\"+escaper) + escaper
			}
		}
	}

	for idx, v := range avars {
		convertParams(v, idx)
	}

	if numericPlaceholder == nil {
		var idx int
		var newSQL strings.Builder

		for _, v := range []byte(sql) {
			if v == '?' {
				if len(vars) > idx {
					newSQL.WriteString(vars[idx])
					idx++
					continue
				}
			}
			newSQL.WriteByte(v)
		}

		sql = newSQL.String()
	} else {
		sql = numericPlaceholder.ReplaceAllString(sql, "$$$1$$")

		sql = numericPlaceholderRe.ReplaceAllStringFunc(sql, func(v string) string {
			num := v[1 : len(v)-1]
			n, _ := strconv.Atoi(num)

			// position var start from 1 ($1, $2)
			n -= 1
			if n >= 0 && n <= len(vars)-1 {
				return vars[n]
			}
			return v
		})
	}

	return sql
}

// isPrintable 检查字符串是否可打印
func isPrintable(s string) bool {
	for _, r := range s {
		if !strconv.IsPrint(r) {
			return false
		}
	}
	return true
}

// PreviewSql 预览查询SQL
func (this *SqlQueryController) PreviewSql(c *gin.Context) {
	var req PreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		this.Error(c, err)
		return
	}

	// 构建字段选择
	var fields string
	if len(req.Fields) > 0 {
		fields = strings.Join(req.Fields, ", ")
	} else {
		fields = "*"
	}

	// 构建基础SQL：SELECT 字段 FROM 表名
	sql := fmt.Sprintf("SELECT %s FROM %s", fields, req.Table)

	// 构建WHERE条件
	whereSql, args, _, err := GetWhereSql(req.Filter)
	if err != nil {
		this.Error(c, err)
		return
	}

	// 如果有WHERE条件，添加到SQL中
	if whereSql != "" {
		sql += " WHERE " + whereSql
	}

	// 添加排序
	if len(req.Sorts) > 0 {
		sql += " ORDER BY "
		for i, sort := range req.Sorts {
			if i > 0 {
				sql += ", "
			}
			sql += sort.Column + " " + sort.Order
		}
	}

	// 添加分页
	if req.Page != nil && req.PageSize != nil {
		offset := (*req.Page - 1) * *req.PageSize
		sql += fmt.Sprintf(" LIMIT %d OFFSET %d", *req.PageSize, offset)
	}

	// 生成可读的SQL
	readableSql := ExplainSQL(sql, nil, `'`, args...)

	// 构建响应数据
	responseData := map[string]interface{}{
		"sql":    readableSql,
		"params": args,
	}

	this.Success(c, "SQL预览成功", responseData)
}

// PreviewUpdateSql 预览更新SQL
func (this *SqlQueryController) PreviewUpdateSql(c *gin.Context) {
	var req PreviewUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		this.Error(c, err)
		return
	}

	// 构建UPDATE SQL语句
	sql := fmt.Sprintf("UPDATE %s SET %s = ? WHERE id = ?", req.Table, req.Column)
	args := []interface{}{req.NewValue, req.Id}

	// 生成可读的SQL
	readableSql := ExplainSQL(sql, nil, `'`, args...)

	// 构建响应数据
	responseData := map[string]interface{}{
		"sql":    readableSql,
		"params": args,
	}

	this.Success(c, "UPDATE SQL预览成功", responseData)
}
