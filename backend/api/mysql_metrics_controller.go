package api

import (
	"ev-plugin/backend/dto"
	"strconv"

	"github.com/spf13/cast"

	"github.com/1340691923/eve-plugin-sdk-go/ev_api"
	"github.com/1340691923/eve-plugin-sdk-go/util"
	"github.com/gin-gonic/gin"
)

type MySQLMetricsController struct {
	BaseController
}

// GetMySQLMetrics 获取MySQL监控指标
func (c *MySQLMetricsController) GetMySQLMetrics(ctx *gin.Context) {
	var req dto.MySQLMetricsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}
	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))

	metrics := &dto.MySQLMetricsResponse{}

	// 获取全局状态变量
	_, statusResult, err := api.MysqlSelectSql(ctx, "mysql", "SHOW GLOBAL STATUS")
	if err != nil {
		c.Error(ctx, err)
		return
	}

	statusVars := make(map[string]string)
	for _, row := range statusResult {
		if len(row) >= 2 {
			statusVars[cast.ToString(row["Variable_name"])] = cast.ToString(row["Value"])
		}
	}

	// 获取全局变量
	_, globalResult, err := api.MysqlSelectSql(ctx, "mysql", "SHOW GLOBAL VARIABLES")
	if err != nil {
		c.Error(ctx, err)
		return
	}

	globalVars := make(map[string]string)
	for _, row := range globalResult {
		if len(row) >= 2 {
			globalVars[cast.ToString(row["Variable_name"])] = cast.ToString(row["Value"])
		}
	}

	// 填充连接指标
	metrics.ConnectionMetrics.ActiveConnections = parseIntOr0(statusVars["Threads_connected"])
	metrics.ConnectionMetrics.MaxConnections = parseIntOr0(globalVars["max_connections"])
	metrics.ConnectionMetrics.TotalConnections = parseIntOr0(statusVars["Connections"])
	metrics.ConnectionMetrics.ThreadsConnected = parseIntOr0(statusVars["Threads_connected"])
	metrics.ConnectionMetrics.ThreadsRunning = parseIntOr0(statusVars["Threads_running"])
	metrics.ConnectionMetrics.ThreadsCreated = parseIntOr0(statusVars["Threads_created"])
	metrics.ConnectionMetrics.AbortedConnects = parseIntOr0(statusVars["Aborted_connects"])

	// 填充查询指标
	uptime := parseIntOr0(statusVars["Uptime"])
	totalQueries := parseIntOr0(statusVars["Queries"])
	if uptime > 0 {
		metrics.QueryMetrics.QueriesPerSecond = float64(totalQueries) / float64(uptime)
	}
	metrics.QueryMetrics.TotalQueries = totalQueries
	metrics.QueryMetrics.SlowQueries = parseIntOr0(statusVars["Slow_queries"])
	metrics.QueryMetrics.QueriesNoIndex = parseIntOr0(statusVars["Select_full_scan"])

	// 填充InnoDB指标
	bpReadRequests := parseIntOr0(statusVars["Innodb_buffer_pool_read_requests"])
	bpReads := parseIntOr0(statusVars["Innodb_buffer_pool_reads"])
	if bpReadRequests > 0 {
		metrics.InnoDBMetrics.BufferPoolHitRate = (1 - float64(bpReads)/float64(bpReadRequests)) * 100
	}
	metrics.InnoDBMetrics.RowsRead = parseIntOr0(statusVars["Innodb_rows_read"])
	metrics.InnoDBMetrics.RowsWritten = parseIntOr0(statusVars["Innodb_rows_written"])
	metrics.InnoDBMetrics.DeadlockCount = parseIntOr0(statusVars["Innodb_deadlocks"])
	metrics.InnoDBMetrics.RedoLogBytes = parseIntOr0(statusVars["Innodb_os_log_written"])

	// 填充系统指标
	metrics.SystemMetrics.BufferPoolSize = parseIntOr0(globalVars["innodb_buffer_pool_size"])

	// 获取主从复制状态
	_, slaveResult, err := api.MysqlSelectSql(ctx, "mysql", "SHOW SLAVE STATUS")
	if err == nil && len(slaveResult) > 0 {
		slaveRow := slaveResult[0]
		if secondsBehindMaster, ok := slaveRow["Seconds_Behind_Master"]; ok && secondsBehindMaster != nil {
			if lag, err := strconv.ParseInt(cast.ToString(secondsBehindMaster), 10, 64); err == nil {
				metrics.ReplicationMetrics.ReplicationLag = lag
			}
		}
		if slaveIORunning, ok := slaveRow["Slave_IO_Running"]; ok {
			metrics.ReplicationMetrics.SlaveIORunning = cast.ToString(slaveIORunning) == "Yes"
		}
		if slaveSQLRunning, ok := slaveRow["Slave_SQL_Running"]; ok {
			metrics.ReplicationMetrics.SlaveSQLRunning = cast.ToString(slaveSQLRunning) == "Yes"
		}
	}

	// 填充网络指标
	metrics.NetworkMetrics.BytesReceived = parseIntOr0(statusVars["Bytes_received"])
	metrics.NetworkMetrics.BytesSent = parseIntOr0(statusVars["Bytes_sent"])

	c.Success(ctx, "指标获取成功", metrics)
}

func parseIntOr0(s string) int64 {
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v
	}
	return 0
}
