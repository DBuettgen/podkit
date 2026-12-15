package container

// LogsOptions configures a container log request.
type LogsOptions struct {
	// Follow keeps the stream open for new log entries.
	Follow bool

	// Stdout includes standard output.
	Stdout bool

	// Stderr includes standard error.
	Stderr bool

	// Timestamps includes timestamps in log entries.
	Timestamps bool

	// Tail limits the number of log lines.
	// An empty value uses the server default.
	Tail string

	// Since includes logs after the specified timestamp.
	Since string

	// Until includes logs before the specified timestamp.
	Until string
}
