// ElasticView插件路由配置包 - 负责注册插件的HTTP接口路由
package router

import (
	"ev-plugin/backend/api"      // 导入API控制器包
	"ev-plugin/backend/response" // 导入响应处理包

	"github.com/1340691923/eve-plugin-sdk-go/backend/web_engine" // 导入ElasticView插件SDK的Web引擎
	// 导入gin框架
)

// WebServer 结构体 - 插件Web服务器的核心结构
// 包含Web引擎和各种控制器的实例
type WebServer struct {
	engine             *web_engine.WebEngine
	sqlPanelController *api.SqlPanelController
}

// NewWebServer 构造函数 - 使用依赖注入模式创建WebServer实例
// 参数 app: ElasticView插件SDK提供的Web引擎实例
// 返回值: 初始化完成的WebServer实例
func NewWebServer(engine *web_engine.WebEngine) *WebServer {
	return &WebServer{
		engine:             engine,
		sqlPanelController: api.NewSqlPanelController(api.NewBaseController(response.NewResponse())),
	}
}

// NewRouter 函数 - ElasticView插件路由注册的入口函数
// 这个函数会被主程序调用，用于注册插件的所有HTTP接口路由
// 参数 engine: ElasticView插件SDK提供的Web引擎实例
func NewRouter(engine *web_engine.WebEngine) {
	// 创建WebServer实例，完成依赖注入
	webSvr := NewWebServer(engine)

	group := webSvr.engine.Group("sql操作", "/api")

	// SQL面板相关接口
	group.POST(true, "SQL面板-执行SQL语句", "/sql/execute", webSvr.sqlPanelController.ExecuteSql)
	group.POST(true, "SQL面板-获取数据库列表", "/sql/databases", webSvr.sqlPanelController.GetDatabases)
	group.POST(true, "SQL面板-获取表列表", "/sql/tables", webSvr.sqlPanelController.GetTables)
	group.POST(true, "SQL面板-获取字段列表", "/sql/columns", webSvr.sqlPanelController.GetColumns)
	group.POST(true, "SQL面板-获取索引列表", "/sql/indexes", webSvr.sqlPanelController.GetIndexes)
	group.GET(true, "SQL面板-导出表结构", "/sql/export/structure", webSvr.sqlPanelController.ExportTableStructure)
	group.GET(true, "SQL面板-导出表数据", "/sql/export/data", webSvr.sqlPanelController.ExportTableData)
	group.GET(true, "SQL面板-导出表数据CSV", "/sql/export/csv", webSvr.sqlPanelController.ExportTableDataCSV)
	group.GET(true, "SQL面板-导出数据库结构", "/sql/export/database/structure", webSvr.sqlPanelController.ExportDatabaseStructure)
	group.POST(true, "SQL面板-删除表", "/sql/delete-table", webSvr.sqlPanelController.DeleteTable)
	group.POST(true, "SQL面板-清空表", "/sql/truncate-table", webSvr.sqlPanelController.TruncateTable)
	group.POST(true, "SQL面板-复制表结构", "/sql/copy-table-structure", webSvr.sqlPanelController.CopyTableStructure)
	group.POST(true, "SQL面板-复制表结构与数据", "/sql/copy-table-structure-and-data", webSvr.sqlPanelController.CopyTableStructureAndData)
	group.POST(true, "SQL面板-获取表信息", "/sql/table-info", webSvr.sqlPanelController.GetTableInfo)

	// SQL查询相关接口
	sqlQueryController := api.NewSqlQueryController()
	group.GET(true, "可视化查询-获取表字段信息", "/sql/columns", sqlQueryController.GetTableColumns)
	group.POST(true, "可视化查询-执行查询SQL", "/sql/query", sqlQueryController.ExecuteQuery)
	group.POST(true, "可视化查询-导出数据", "/sql/export", sqlQueryController.ExportData)
	group.POST(true, "可视化查询-执行更新SQL", "/sql/update", sqlQueryController.ExecuteUpdate)
	group.POST(false, "可视化查询-预览SQL", "/sql/preview", sqlQueryController.PreviewSql)
	group.POST(false, "可视化查询-预览更新SQL", "/sql/preview-update", sqlQueryController.PreviewUpdateSql)

	// MySQL指标监控接口
	mysqlMetricsController := &api.MySQLMetricsController{}
	group.POST(true, "获取MySQL监控指标", "/mysql/metrics", mysqlMetricsController.GetMySQLMetrics)
}
