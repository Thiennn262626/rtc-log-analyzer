package model

import "time"

// MetricScores100 holds individual 0-100 quality scores and their arithmetic mean.
type MetricScores100 struct {
	PacketLossScore        float64 `json:"packetLossScore" bson:"packetLossScore"`
	BitrateScore           float64 `json:"bitrateScore" bson:"bitrateScore"`
	JitterScore            float64 `json:"jitterScore" bson:"jitterScore"`
	JitterBufferDelayScore float64 `json:"jitterBufferDelayScore" bson:"jitterBufferDelayScore"`
	ConcealmentScore       float64 `json:"concealmentScore" bson:"concealmentScore"`
	AudioActivityScore     float64 `json:"audioActivityScore" bson:"audioActivityScore"`
	RTTScore               float64 `json:"rttScore" bson:"rttScore"`
	AverageScore           float64 `json:"averageScore" bson:"averageScore"`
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
	MeetingID        string    `json:"meetingId" bson:"meetingId"`
	UserID           string    `json:"userId" bson:"userId"`
	LogFileID        string    `json:"logFileId,omitempty" bson:"logFileId,omitempty"`
	ActiveRunID      string    `json:"activeRunId,omitempty" bson:"activeRunId,omitempty"`
	SnapshotCount    int       `json:"snapshotCount" bson:"snapshotCount"`
	PeerConnections  int       `json:"peerConnections" bson:"peerConnections"`
	TotalMinutes     int       `json:"totalMinutes" bson:"totalMinutes"`
	FirstTimestampMs int64     `json:"firstTimestampMs" bson:"firstTimestampMs"`
	LastTimestampMs  int64     `json:"lastTimestampMs" bson:"lastTimestampMs"`
	AnalyzedAt       time.Time `json:"analyzedAt,omitempty" bson:"analyzedAt,omitempty"`

	// Session totals
	TotalPacketsSent              int64   `json:"totalPacketsSent" bson:"totalPacketsSent"`
	TotalPacketsReceived          int64   `json:"totalPacketsReceived" bson:"totalPacketsReceived"`
	TotalPacketsLost              int64   `json:"totalPacketsLost" bson:"totalPacketsLost"`
	TotalBytesSent                int64   `json:"totalBytesSent" bson:"totalBytesSent"`
	TotalBytesReceived            int64   `json:"totalBytesReceived" bson:"totalBytesReceived"`
	TotalConcealedSamples         int64   `json:"totalConcealedSamples" bson:"totalConcealedSamples"`
	TotalSilentConcealedSamples   int64   `json:"totalSilentConcealedSamples" bson:"totalSilentConcealedSamples"`
	TotalConcealmentEvents        int64   `json:"totalConcealmentEvents" bson:"totalConcealmentEvents"`
	TotalSamplesReceived          int64   `json:"totalSamplesReceived" bson:"totalSamplesReceived"`
	TotalAudioEnergy              float64 `json:"totalAudioEnergy" bson:"totalAudioEnergy"`
	TotalJitterBufferDelay        float64 `json:"totalJitterBufferDelay" bson:"totalJitterBufferDelay"`
	TotalJitterBufferEmittedCount int64   `json:"totalJitterBufferEmittedCount" bson:"totalJitterBufferEmittedCount"`

	// Session averages & extremes
	AvgPacketLossRatePct        float64 `json:"avgPacketLossRatePct" bson:"avgPacketLossRatePct"`
	AvgInboundBitrateKbps       float64 `json:"avgInboundBitrateKbps" bson:"avgInboundBitrateKbps"`
	AvgOutboundBitrateKbps      float64 `json:"avgOutboundBitrateKbps" bson:"avgOutboundBitrateKbps"`
	AvgJitterMs                 float64 `json:"avgJitterMs" bson:"avgJitterMs"`
	AvgJitterBufferDelayMs      float64 `json:"avgJitterBufferDelayMs" bson:"avgJitterBufferDelayMs"`
	AvgConcealmentRatePct       float64 `json:"avgConcealmentRatePct" bson:"avgConcealmentRatePct"`
	AvgActiveConcealmentRatePct float64 `json:"avgActiveConcealmentRatePct" bson:"avgActiveConcealmentRatePct"`
	AvgAudioLevel               float64 `json:"avgAudioLevel" bson:"avgAudioLevel"`
	AvgRTTMs                    float64 `json:"avgRttMs" bson:"avgRttMs"`
	MaxRTTMs                    float64 `json:"maxRttMs" bson:"maxRttMs"`

	// Overall scores
	MOS       float64         `json:"mos" bson:"mos"`
	Scores    MetricScores100 `json:"scores" bson:"scores"`
	Diagnosis []DiagnosisQA   `json:"diagnosis,omitempty" bson:"diagnosis,omitempty"`
}

// DiagnosisQA represents one diagnostic question backed by quantitative metrics.
type DiagnosisQA struct {
	ID       string `json:"id" bson:"id"`
	Question string `json:"question" bson:"question"`
	Status   string `json:"status" bson:"status"` // "good", "warning", "critical", "info"
	Answer   string `json:"answer" bson:"answer"`
	Evidence string `json:"evidence" bson:"evidence"`
}

// UserAnalysisResult is the complete output of analyzing one user's WebRTC log stream.
type UserAnalysisResult struct {
	Summary   UserAudioSummary    `json:"summary"`
	Timeline  []MinuteAudioMetric `json:"timeline"`
	Diagnosis []DiagnosisQA       `json:"diagnosis"`
}

// MeetingDiagnosisReport aggregates quality metrics and diagnosis across all users in a meeting.
type MeetingDiagnosisReport struct {
	MeetingID   string             `json:"meetingId" bson:"_id"`
	UserCount   int                `json:"userCount" bson:"userCount"`
	AvgMOS      float64            `json:"avgMos" bson:"avgMos"`
	AvgScore100 float64            `json:"avgScore100" bson:"avgScore100"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
	Users       []UserAudioSummary `json:"users" bson:"-"`
	Diagnosis   []DiagnosisQA      `json:"diagnosis" bson:"diagnosis"`
}
