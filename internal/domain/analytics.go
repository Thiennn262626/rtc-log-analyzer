package domain

// MetricScores100 holds individual 0-100 quality scores and their arithmetic mean.
type MetricScores100 struct {
	PacketLossScore        float64 `json:"packetLossScore"`
	BitrateScore           float64 `json:"bitrateScore"`
	JitterScore            float64 `json:"jitterScore"`
	JitterBufferDelayScore float64 `json:"jitterBufferDelayScore"`
	ConcealmentScore       float64 `json:"concealmentScore"`
	AudioActivityScore     float64 `json:"audioActivityScore"`
	RTTScore               float64 `json:"rttScore"`
	AverageScore           float64 `json:"averageScore"`
}

// MinuteAudioMetric represents aggregated WebRTC audio metrics for one 1-minute bucket.
type MinuteAudioMetric struct {
	MinuteIndex       int     `json:"minuteIndex"`
	BucketTimestampMs int64   `json:"bucketTimestampMs"`
	SampleCount       int     `json:"sampleCount"`
	DurationSeconds   float64 `json:"durationSeconds"`

	// Delta packet & byte counters within this minute
	PacketsSent     int64 `json:"packetsSent"`
	PacketsReceived int64 `json:"packetsReceived"`
	PacketsLost     int64 `json:"packetsLost"`
	BytesSent       int64 `json:"bytesSent"`
	BytesReceived   int64 `json:"bytesReceived"`

	// Jitter & buffer metrics
	Jitter                   float64 `json:"jitter"`
	JitterMs                 float64 `json:"jitterMs"`
	JitterBufferDelay        float64 `json:"jitterBufferDelay"`
	JitterBufferEmittedCount int64   `json:"jitterBufferEmittedCount"`
	AvgJitterBufferDelayMs   float64 `json:"avgJitterBufferDelayMs"`

	// Concealment & audio energy deltas
	ConcealedSamples       int64   `json:"concealedSamples"`
	SilentConcealedSamples int64   `json:"silentConcealedSamples"`
	ConcealmentEvents      int64   `json:"concealmentEvents"`
	TotalSamplesReceived   int64   `json:"totalSamplesReceived"`
	TotalAudioEnergy       float64 `json:"totalAudioEnergy"`

	// Averaged gauges
	AudioLevel float64 `json:"audioLevel"`
	AudioRTTMs float64 `json:"audio_rtt_ms"`
	MaxRTTMs   float64 `json:"max_rtt_ms"`

	// Derived rates
	PacketLossRatePct        float64 `json:"packetLossRatePct"`
	InboundBitrateKbps       float64 `json:"inboundBitrateKbps"`
	OutboundBitrateKbps      float64 `json:"outboundBitrateKbps"`
	ConcealmentRatePct       float64 `json:"concealmentRatePct"`
	ActiveConcealmentRatePct float64 `json:"activeConcealmentRatePct"`

	// Quality scores for this minute
	MOS    float64         `json:"mos"`
	Scores MetricScores100 `json:"scores"`
}

// UserAudioSummary summarizes a user's overall audio quality across an entire log session.
type UserAudioSummary struct {
	MeetingID        string `json:"meetingId"`
	UserID           string `json:"userId"`
	SnapshotCount    int    `json:"snapshotCount"`
	PeerConnections  int    `json:"peerConnections"`
	TotalMinutes     int    `json:"totalMinutes"`
	FirstTimestampMs int64  `json:"firstTimestampMs"`
	LastTimestampMs  int64  `json:"lastTimestampMs"`

	// Session totals
	TotalPacketsSent              int64   `json:"totalPacketsSent"`
	TotalPacketsReceived          int64   `json:"totalPacketsReceived"`
	TotalPacketsLost              int64   `json:"totalPacketsLost"`
	TotalBytesSent                int64   `json:"totalBytesSent"`
	TotalBytesReceived            int64   `json:"totalBytesReceived"`
	TotalConcealedSamples         int64   `json:"totalConcealedSamples"`
	TotalSilentConcealedSamples   int64   `json:"totalSilentConcealedSamples"`
	TotalConcealmentEvents        int64   `json:"totalConcealmentEvents"`
	TotalSamplesReceived          int64   `json:"totalSamplesReceived"`
	TotalAudioEnergy              float64 `json:"totalAudioEnergy"`
	TotalJitterBufferDelay        float64 `json:"totalJitterBufferDelay"`
	TotalJitterBufferEmittedCount int64   `json:"totalJitterBufferEmittedCount"`

	// Session averages & extremes
	AvgPacketLossRatePct        float64 `json:"avgPacketLossRatePct"`
	AvgInboundBitrateKbps       float64 `json:"avgInboundBitrateKbps"`
	AvgOutboundBitrateKbps      float64 `json:"avgOutboundBitrateKbps"`
	AvgJitterMs                 float64 `json:"avgJitterMs"`
	AvgJitterBufferDelayMs      float64 `json:"avgJitterBufferDelayMs"`
	AvgConcealmentRatePct       float64 `json:"avgConcealmentRatePct"`
	AvgActiveConcealmentRatePct float64 `json:"avgActiveConcealmentRatePct"`
	AvgAudioLevel               float64 `json:"avgAudioLevel"`
	AvgRTTMs                    float64 `json:"avgRttMs"`
	MaxRTTMs                    float64 `json:"maxRttMs"`

	// Overall scores
	MOS    float64         `json:"mos"`
	Scores MetricScores100 `json:"scores"`
}

// DiagnosisQA represents one diagnostic question backed by quantitative metrics.
type DiagnosisQA struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Status   string `json:"status"` // "good", "warning", "critical", "info"
	Answer   string `json:"answer"`
	Evidence string `json:"evidence"`
}

// UserAnalysisResult is the complete output of analyzing one user's WebRTC log stream.
type UserAnalysisResult struct {
	Summary   UserAudioSummary    `json:"summary"`
	Timeline  []MinuteAudioMetric `json:"timeline"`
	Diagnosis []DiagnosisQA       `json:"diagnosis"`
}

// MeetingDiagnosisReport aggregates quality metrics and diagnosis across all users in a meeting.
type MeetingDiagnosisReport struct {
	MeetingID   string             `json:"meetingId"`
	UserCount   int                `json:"userCount"`
	AvgMOS      float64            `json:"avgMos"`
	AvgScore100 float64            `json:"avgScore100"`
	Users       []UserAudioSummary `json:"users"`
	Diagnosis   []DiagnosisQA      `json:"diagnosis"`
}
