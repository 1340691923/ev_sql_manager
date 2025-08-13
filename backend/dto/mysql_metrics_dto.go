package dto

// MySQLMetricsResponse 包含所有MySQL监控指标
type MySQLMetricsResponse struct {
	// 连接与线程相关指标
	ConnectionMetrics struct {
		ActiveConnections int64 `json:"activeConnections"` // 当前活跃连接数
		MaxConnections    int64 `json:"maxConnections"`    // 最大连接数
		TotalConnections  int64 `json:"totalConnections"`  // 历史连接总数
		ThreadsConnected  int64 `json:"threadsConnected"`  // 当前连接的线程数
		ThreadsRunning    int64 `json:"threadsRunning"`    // 活跃线程数
		ThreadsCreated    int64 `json:"threadsCreated"`    // 已创建的线程数
		AbortedConnects   int64 `json:"abortedConnects"`   // 失败的连接尝试次数
	} `json:"connectionMetrics"`

	// 查询性能相关指标
	QueryMetrics struct {
		QueriesPerSecond  float64 `json:"queriesPerSecond"`  // 每秒查询量
		TotalQueries      int64   `json:"totalQueries"`      // 总查询数
		SlowQueries       int64   `json:"slowQueries"`       // 慢查询数量
		QueriesNoIndex    int64   `json:"queriesNoIndex"`    // 未使用索引的查询数量
		QueryCacheHitRate float64 `json:"queryCacheHitRate"` // 查询缓存命中率
	} `json:"queryMetrics"`

	// InnoDB相关指标
	InnoDBMetrics struct {
		BufferPoolHitRate    float64 `json:"bufferPoolHitRate"`    // 缓冲池命中率
		BufferPoolDirtyPages float64 `json:"bufferPoolDirtyPages"` // 脏页比例
		RowsRead             int64   `json:"rowsRead"`             // 读取的行数
		RowsWritten          int64   `json:"rowsWritten"`          // 写入的行数
		RowLockTimeAvg       float64 `json:"rowLockTimeAvg"`       // 平均行锁时间
		DeadlockCount        int64   `json:"deadlockCount"`        // 死锁次数
		RedoLogBytes         int64   `json:"redoLogBytes"`         // 重做日志写入量
	} `json:"innodbMetrics"`

	// 系统资源指标
	SystemMetrics struct {
		CPUUsage        float64 `json:"cpuUsage"`        // CPU使用率
		MemoryUsage     int64   `json:"memoryUsage"`     // 内存使用量
		BufferPoolSize  int64   `json:"bufferPoolSize"`  // innodb_buffer_pool_size
		TempTableMemory int64   `json:"tempTableMemory"` // 临时表内存使用
		DataFileSize    int64   `json:"dataFileSize"`    // 数据文件大小
		LogFileSize     int64   `json:"logFileSize"`     // 日志文件大小
	} `json:"systemMetrics"`

	// 复制相关指标
	ReplicationMetrics struct {
		ReplicationLag  int64 `json:"replicationLag"`  // 主从延迟（秒）
		SlaveIORunning  bool  `json:"slaveIORunning"`  // IO线程状态
		SlaveSQLRunning bool  `json:"slaveSQLRunning"` // SQL线程状态
	} `json:"replicationMetrics"`

	// 网络流量指标
	NetworkMetrics struct {
		BytesReceived int64 `json:"bytesReceived"` // 接收的字节数
		BytesSent     int64 `json:"bytesSent"`     // 发送的字节数
	} `json:"networkMetrics"`
}

// MySQLMetricsRequest 请求参数
type MySQLMetricsRequest struct {
	DataSourceId int `json:"dataSourceId" binding:"required"`
}
