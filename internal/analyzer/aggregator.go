package analyzer

import (
	"math"
	"sort"

	"rtc-log-analyzer/internal/domain"
	"rtc-log-analyzer/internal/parser"
)

const opusSampleRateHz = 48000.0

type streamKey struct {
	pcID       string
	streamType string
	ssrc       uint32
}

type streamState struct {
	lastStats parser.AudioStreamStats
	lastTS    int64
}

type minuteAccumulator struct {
	bucketTimestampMs int64
	sampleCount       int

	// Sum of time intervals for bitrate calculation
	inboundActiveSeconds  float64
	outboundActiveSeconds float64

	// Delta counters
	packetsSent              int64
	packetsReceived          int64
	packetsLost              int64
	bytesSent                int64
	bytesReceived            int64
	jitterBufferDelay        float64
	jitterBufferEmittedCount int64
	concealedSamples         int64
	silentConcealedSamples   int64
	concealmentEvents        int64
	totalSamplesReceived     int64
	totalAudioEnergy         float64

	// Gauges for averaging within the minute
	sumJitter        float64
	jitterSamples    int
	sumAudioLevel    float64
	audioLvlSamples  int
	sumRTTMs         float64
	rttSamples       int
	maxRTTMs         float64
}

// Aggregator groups WebRTC audio snapshots into 1-minute buckets and computes counter deltas per stream.
type Aggregator struct {
	prevStreams   map[streamKey]streamState
	pcIDs         map[string]struct{}
	buckets       map[int64]*minuteAccumulator
	snapshotCount int
	firstTS       int64
	lastTS        int64
}

// NewAggregator initializes a stateful aggregator for a single user's log stream.
func NewAggregator() *Aggregator {
	return &Aggregator{
		prevStreams: make(map[streamKey]streamState),
		pcIDs:       make(map[string]struct{}),
		buckets:     make(map[int64]*minuteAccumulator),
	}
}

// AddSnapshot ingests one parsed SnapshotReport, tracking cumulative counter deltas per (pcId, type, ssrc).
func (a *Aggregator) AddSnapshot(report parser.SnapshotReport) {
	if report.Timestamp <= 0 {
		return
	}

	a.snapshotCount++
	if a.firstTS == 0 || report.Timestamp < a.firstTS {
		a.firstTS = report.Timestamp
	}
	if report.Timestamp > a.lastTS {
		a.lastTS = report.Timestamp
	}
	if report.PCID != "" {
		a.pcIDs[report.PCID] = struct{}{}
	}

	bucketTS := (report.Timestamp / 60000) * 60000
	acc, ok := a.buckets[bucketTS]
	if !ok {
		acc = &minuteAccumulator{bucketTimestampMs: bucketTS}
		a.buckets[bucketTS] = acc
	}
	acc.sampleCount++

	// Track RTT per snapshot (even if no inbound stream is active)
	if report.AudioRTTMs > 0 {
		acc.sumRTTMs += report.AudioRTTMs
		acc.rttSamples++
		if report.AudioRTTMs > acc.maxRTTMs {
			acc.maxRTTMs = report.AudioRTTMs
		}
	}

	// Process inbound audio streams
	var snapInboundActive float64
	for _, curr := range report.InboundStreams {
		key := streamKey{pcID: report.PCID, streamType: curr.Type, ssrc: curr.SSRC}
		prev, exists := a.prevStreams[key]

		var (
			dPktsRecv    int64
			dPktsLost    int64
			dBytesRecv   int64
			dJbDelay     float64
			dJbEmit      int64
			dConc        int64
			dSilConc     int64
			dConcEvents  int64
			dTotSamples  int64
			dEnergy      float64
			intervalSec  float64
		)

		if !exists {
			// First observation of this stream: capture initial values and estimate duration from samples
			dPktsRecv = curr.PacketsReceived
			dPktsLost = curr.PacketsLost
			dBytesRecv = curr.BytesReceived
			dJbDelay = curr.JitterBufferDelay
			dJbEmit = curr.JitterBufferEmittedCount
			dConc = curr.ConcealedSamples
			dSilConc = curr.SilentConcealedSamples
			dConcEvents = curr.ConcealmentEvents
			dTotSamples = curr.TotalSamplesReceived
			dEnergy = curr.TotalAudioEnergy

			if curr.TotalSamplesReceived > 0 {
				intervalSec = math.Min(60.0, float64(curr.TotalSamplesReceived)/opusSampleRateHz)
			} else if curr.PacketsReceived > 0 {
				intervalSec = float64(curr.PacketsReceived) * 0.02 // 20ms per Opus packet fallback
			}
		} else {
			dPktsRecv = positiveIntDelta(curr.PacketsReceived, prev.lastStats.PacketsReceived)
			dPktsLost = positiveIntDelta(curr.PacketsLost, prev.lastStats.PacketsLost)
			dBytesRecv = positiveIntDelta(curr.BytesReceived, prev.lastStats.BytesReceived)
			dJbDelay = positiveFloatDelta(curr.JitterBufferDelay, prev.lastStats.JitterBufferDelay)
			dJbEmit = positiveIntDelta(curr.JitterBufferEmittedCount, prev.lastStats.JitterBufferEmittedCount)
			dConc = positiveIntDelta(curr.ConcealedSamples, prev.lastStats.ConcealedSamples)
			dSilConc = positiveIntDelta(curr.SilentConcealedSamples, prev.lastStats.SilentConcealedSamples)
			dConcEvents = positiveIntDelta(curr.ConcealmentEvents, prev.lastStats.ConcealmentEvents)
			dTotSamples = positiveIntDelta(curr.TotalSamplesReceived, prev.lastStats.TotalSamplesReceived)
			dEnergy = positiveFloatDelta(curr.TotalAudioEnergy, prev.lastStats.TotalAudioEnergy)

			if report.Timestamp > prev.lastTS {
				intervalSec = float64(report.Timestamp-prev.lastTS) / 1000.0
			}
		}

		acc.packetsReceived += dPktsRecv
		acc.packetsLost += dPktsLost
		acc.bytesReceived += dBytesRecv
		acc.jitterBufferDelay += dJbDelay
		acc.jitterBufferEmittedCount += dJbEmit
		acc.concealedSamples += dConc
		acc.silentConcealedSamples += dSilConc
		acc.concealmentEvents += dConcEvents
		acc.totalSamplesReceived += dTotSamples
		acc.totalAudioEnergy += dEnergy

		if intervalSec > snapInboundActive && (dPktsRecv > 0 || dTotSamples > 0) {
			snapInboundActive = intervalSec
		}

		if curr.PacketsReceived > 0 || curr.Jitter > 0 {
			acc.sumJitter += curr.Jitter
			acc.jitterSamples++
		}
		if curr.AudioLevel > 0 || curr.PacketsReceived > 0 {
			acc.sumAudioLevel += curr.AudioLevel
			acc.audioLvlSamples++
		}

		a.prevStreams[key] = streamState{lastStats: curr, lastTS: report.Timestamp}
	}
	acc.inboundActiveSeconds += snapInboundActive

	// Process outbound audio streams
	var snapOutboundActive float64
	for _, curr := range report.OutboundStreams {
		key := streamKey{pcID: report.PCID, streamType: curr.Type, ssrc: curr.SSRC}
		prev, exists := a.prevStreams[key]

		var (
			dPktsSent   int64
			dBytesSent  int64
			intervalSec float64
		)

		if !exists {
			dPktsSent = curr.PacketsSent
			dBytesSent = curr.BytesSent
			if curr.PacketsSent > 0 {
				intervalSec = math.Min(60.0, float64(curr.PacketsSent)*0.02)
			}
		} else {
			dPktsSent = positiveIntDelta(curr.PacketsSent, prev.lastStats.PacketsSent)
			dBytesSent = positiveIntDelta(curr.BytesSent, prev.lastStats.BytesSent)
			if report.Timestamp > prev.lastTS {
				intervalSec = float64(report.Timestamp-prev.lastTS) / 1000.0
			}
		}

		acc.packetsSent += dPktsSent
		acc.bytesSent += dBytesSent
		if intervalSec > snapOutboundActive && dPktsSent > 0 {
			snapOutboundActive = intervalSec
		}

		a.prevStreams[key] = streamState{lastStats: curr, lastTS: report.Timestamp}
	}
	acc.outboundActiveSeconds += snapOutboundActive
}

// Finalize computes ordered 1-minute metrics and session-level summary with MOS and 100-point scores.
func (a *Aggregator) Finalize(meetingID, userID string) ([]domain.MinuteAudioMetric, domain.UserAudioSummary) {
	keys := make([]int64, 0, len(a.buckets))
	for k := range a.buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	timeline := make([]domain.MinuteAudioMetric, 0, len(keys))

	var (
		sumSummaryJitter        float64
		sumSummaryJitterCount   int
		sumSummaryAudioLvl      float64
		sumSummaryAudioLvlCount int
		sumSummaryRTT           float64
		sumSummaryRTTCount      int
		maxRTT                  float64
		totalInboundDuration    float64
		totalOutboundDuration   float64
	)

	summary := domain.UserAudioSummary{
		MeetingID:        meetingID,
		UserID:           userID,
		SnapshotCount:    a.snapshotCount,
		PeerConnections:  len(a.pcIDs),
		TotalMinutes:     len(keys),
		FirstTimestampMs: a.firstTS,
		LastTimestampMs:  a.lastTS,
	}

	for idx, tsKey := range keys {
		acc := a.buckets[tsKey]

		durationSec := math.Max(acc.inboundActiveSeconds, acc.outboundActiveSeconds)
		if durationSec <= 0 {
			durationSec = 60.0
		}

		avgJitterSec := safeDiv(acc.sumJitter, float64(acc.jitterSamples))
		avgJitterMs := avgJitterSec * 1000.0
		avgAudioLvl := safeDiv(acc.sumAudioLevel, float64(acc.audioLvlSamples))
		avgRTTMs := safeDiv(acc.sumRTTMs, float64(acc.rttSamples))

		var avgJBDelayMs float64
		if acc.jitterBufferEmittedCount > 0 {
			avgJBDelayMs = (acc.jitterBufferDelay / float64(acc.jitterBufferEmittedCount)) * 1000.0
		}

		totalPkts := acc.packetsReceived + acc.packetsLost
		var lossRatePct float64
		if totalPkts > 0 {
			lossRatePct = (float64(acc.packetsLost) / float64(totalPkts)) * 100.0
		}

		var inboundBitrateKbps float64
		if acc.inboundActiveSeconds > 0 {
			inboundBitrateKbps = (float64(acc.bytesReceived) * 8.0) / (acc.inboundActiveSeconds * 1000.0)
		}

		var outboundBitrateKbps float64
		if acc.outboundActiveSeconds > 0 {
			outboundBitrateKbps = (float64(acc.bytesSent) * 8.0) / (acc.outboundActiveSeconds * 1000.0)
		}

		var concealRatePct, activeConcealRatePct float64
		if acc.totalSamplesReceived > 0 {
			concealRatePct = (float64(acc.concealedSamples) / float64(acc.totalSamplesReceived)) * 100.0
			activeConc := positiveIntDelta(acc.concealedSamples, acc.silentConcealedSamples)
			activeConcealRatePct = (float64(activeConc) / float64(acc.totalSamplesReceived)) * 100.0
		}

		m := domain.MinuteAudioMetric{
			MinuteIndex:              idx + 1,
			BucketTimestampMs:        acc.bucketTimestampMs,
			SampleCount:              acc.sampleCount,
			DurationSeconds:          round2(durationSec),
			PacketsSent:              acc.packetsSent,
			PacketsReceived:          acc.packetsReceived,
			PacketsLost:              acc.packetsLost,
			BytesSent:                acc.bytesSent,
			BytesReceived:            acc.bytesReceived,
			Jitter:                   round6(avgJitterSec),
			JitterMs:                 round2(avgJitterMs),
			JitterBufferDelay:        round2(acc.jitterBufferDelay),
			JitterBufferEmittedCount: acc.jitterBufferEmittedCount,
			AvgJitterBufferDelayMs:   round2(avgJBDelayMs),
			ConcealedSamples:         acc.concealedSamples,
			SilentConcealedSamples:   acc.silentConcealedSamples,
			ConcealmentEvents:        acc.concealmentEvents,
			TotalSamplesReceived:     acc.totalSamplesReceived,
			TotalAudioEnergy:         round6(acc.totalAudioEnergy),
			AudioLevel:               round6(avgAudioLvl),
			AudioRTTMs:               round2(avgRTTMs),
			MaxRTTMs:                 round2(acc.maxRTTMs),
			PacketLossRatePct:        round2(lossRatePct),
			InboundBitrateKbps:       round2(inboundBitrateKbps),
			OutboundBitrateKbps:      round2(outboundBitrateKbps),
			ConcealmentRatePct:       round2(concealRatePct),
			ActiveConcealmentRatePct: round2(activeConcealRatePct),
		}

		m.MOS = CalculateMOS(m.AudioRTTMs, m.JitterMs, m.PacketLossRatePct)
		m.Scores = ScoreMetrics100(m)
		timeline = append(timeline, m)

		// Accumulate session totals
		summary.TotalPacketsSent += acc.packetsSent
		summary.TotalPacketsReceived += acc.packetsReceived
		summary.TotalPacketsLost += acc.packetsLost
		summary.TotalBytesSent += acc.bytesSent
		summary.TotalBytesReceived += acc.bytesReceived
		summary.TotalConcealedSamples += acc.concealedSamples
		summary.TotalSilentConcealedSamples += acc.silentConcealedSamples
		summary.TotalConcealmentEvents += acc.concealmentEvents
		summary.TotalSamplesReceived += acc.totalSamplesReceived
		summary.TotalAudioEnergy += acc.totalAudioEnergy
		summary.TotalJitterBufferDelay += acc.jitterBufferDelay
		summary.TotalJitterBufferEmittedCount += acc.jitterBufferEmittedCount

		sumSummaryJitter += acc.sumJitter
		sumSummaryJitterCount += acc.jitterSamples
		sumSummaryAudioLvl += acc.sumAudioLevel
		sumSummaryAudioLvlCount += acc.audioLvlSamples
		sumSummaryRTT += acc.sumRTTMs
		sumSummaryRTTCount += acc.rttSamples
		if acc.maxRTTMs > maxRTT {
			maxRTT = acc.maxRTTMs
		}
		totalInboundDuration += acc.inboundActiveSeconds
		totalOutboundDuration += acc.outboundActiveSeconds
	}

	summary.TotalAudioEnergy = round6(summary.TotalAudioEnergy)
	summary.TotalJitterBufferDelay = round2(summary.TotalJitterBufferDelay)

	totalPkts := summary.TotalPacketsReceived + summary.TotalPacketsLost
	if totalPkts > 0 {
		summary.AvgPacketLossRatePct = round2((float64(summary.TotalPacketsLost) / float64(totalPkts)) * 100.0)
	}
	if totalInboundDuration > 0 {
		summary.AvgInboundBitrateKbps = round2((float64(summary.TotalBytesReceived) * 8.0) / (totalInboundDuration * 1000.0))
	}
	if totalOutboundDuration > 0 {
		summary.AvgOutboundBitrateKbps = round2((float64(summary.TotalBytesSent) * 8.0) / (totalOutboundDuration * 1000.0))
	}
	summary.AvgJitterMs = round2(safeDiv(sumSummaryJitter, float64(sumSummaryJitterCount)) * 1000.0)
	if summary.TotalJitterBufferEmittedCount > 0 {
		summary.AvgJitterBufferDelayMs = round2((summary.TotalJitterBufferDelay / float64(summary.TotalJitterBufferEmittedCount)) * 1000.0)
	}
	if summary.TotalSamplesReceived > 0 {
		summary.AvgConcealmentRatePct = round2((float64(summary.TotalConcealedSamples) / float64(summary.TotalSamplesReceived)) * 100.0)
		activeConc := positiveIntDelta(summary.TotalConcealedSamples, summary.TotalSilentConcealedSamples)
		summary.AvgActiveConcealmentRatePct = round2((float64(activeConc) / float64(summary.TotalSamplesReceived)) * 100.0)
	}
	summary.AvgAudioLevel = round6(safeDiv(sumSummaryAudioLvl, float64(sumSummaryAudioLvlCount)))
	summary.AvgRTTMs = round2(safeDiv(sumSummaryRTT, float64(sumSummaryRTTCount)))
	summary.MaxRTTMs = round2(maxRTT)

	if summary.SnapshotCount == 0 {
		return timeline, summary
	}

	summary.MOS = CalculateMOS(summary.AvgRTTMs, summary.AvgJitterMs, summary.AvgPacketLossRatePct)
	summary.Scores = ScoreMetrics100(domain.MinuteAudioMetric{
		PacketsSent:              summary.TotalPacketsSent,
		PacketsReceived:          summary.TotalPacketsReceived,
		PacketLossRatePct:        summary.AvgPacketLossRatePct,
		InboundBitrateKbps:       summary.AvgInboundBitrateKbps,
		OutboundBitrateKbps:      summary.AvgOutboundBitrateKbps,
		JitterMs:                 summary.AvgJitterMs,
		AvgJitterBufferDelayMs:   summary.AvgJitterBufferDelayMs,
		ActiveConcealmentRatePct: summary.AvgActiveConcealmentRatePct,
		AudioLevel:               summary.AvgAudioLevel,
		TotalAudioEnergy:         summary.TotalAudioEnergy,
		AudioRTTMs:               summary.AvgRTTMs,
	})

	return timeline, summary
}

func positiveIntDelta(curr, prev int64) int64 {
	if curr >= prev {
		return curr - prev
	}
	// Counter reset on peer connection restart
	return curr
}

func positiveFloatDelta(curr, prev float64) float64 {
	if curr >= prev {
		return curr - prev
	}
	return curr
}

func safeDiv(num, den float64) float64 {
	if den == 0 {
		return 0
	}
	return num / den
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round6(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}
