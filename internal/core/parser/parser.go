package parser

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"strings"
)

// RawStatsEntry represents a generic entry in the WebRTC "stats" array.
type RawStatsEntry struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Kind      string  `json:"kind"`
	MediaType string  `json:"mediaType"`
	Timestamp float64 `json:"timestamp"`
	SSRC      uint32  `json:"ssrc"`

	// candidate-pair fields
	Nominated            bool    `json:"nominated"`
	State                string  `json:"state"`
	CurrentRoundTripTime float64 `json:"currentRoundTripTime"`
	TotalRoundTripTime   float64 `json:"totalRoundTripTime"`

	// RTP Packet & Byte counters
	PacketsSent     int64 `json:"packetsSent"`
	PacketsReceived int64 `json:"packetsReceived"`
	PacketsLost     int64 `json:"packetsLost"`
	BytesSent       int64 `json:"bytesSent"`
	BytesReceived   int64 `json:"bytesReceived"`

	// Jitter & Buffer
	Jitter                  float64 `json:"jitter"`
	JitterBufferDelay       float64 `json:"jitterBufferDelay"`
	JitterBufferEmittedCount int64  `json:"jitterBufferEmittedCount"`

	// Concealment
	ConcealedSamples       int64 `json:"concealedSamples"`
	SilentConcealedSamples int64 `json:"silentConcealedSamples"`
	ConcealmentEvents      int64 `json:"concealmentEvents"`

	// Audio Level & Energy
	AudioLevel           float64 `json:"audioLevel"`
	TotalSamplesReceived int64   `json:"totalSamplesReceived"`
	TotalAudioEnergy     float64 `json:"totalAudioEnergy"`
}

// RawLineSnapshot represents the top-level JSON structure of each log line.
type RawLineSnapshot struct {
	PCID  string          `json:"pcId"`
	TS    int64           `json:"ts"`
	Stats []RawStatsEntry `json:"stats"`
}

// StreamParser provides streaming parser capabilities for WebRTC log data.
type StreamParser struct{}

func NewStreamParser() *StreamParser {
	return &StreamParser{}
}

// ParseStream reads lines from reader using streaming, extracting audio stats snapshots.
func (p *StreamParser) ParseStream(ctx context.Context, r io.Reader, onSnapshot func(report SnapshotReport) error) error {
	reader := bufio.NewReaderSize(r, 256*1024) // 256KB read buffer
	lineNum := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			lineNum++
			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}

			// Quick filter: check if line contains "stats"
			if !bytes.Contains(line, []byte(`"stats"`)) {
				continue
			}

			var raw RawLineSnapshot
			if jsonErr := json.Unmarshal(line, &raw); jsonErr != nil {
				// Some client log lines might be malformed or non-standard, log warning and continue streaming
				log.Printf("[StreamParser] Warning: Skipping malformed line %d: %v\n", lineNum, jsonErr)
				continue
			}

			if len(raw.Stats) == 0 {
				continue
			}

			report := p.extractAudioReport(raw)
			if err := onSnapshot(report); err != nil {
				return err
			}
		}

		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
	}

	return nil
}

func (p *StreamParser) extractAudioReport(raw RawLineSnapshot) SnapshotReport {
	report := SnapshotReport{
		PCID:      raw.PCID,
		Timestamp: raw.TS,
	}

	var nominatedRTT float64
	var hasNominated bool
	var fallbackRTT float64

	// 1. First pass: prioritize nominated candidate-pair RTT, fallback to succeeded pair only if no nominated pair exists
	for _, entry := range raw.Stats {
		if entry.Type != "candidate-pair" {
			continue
		}
		if entry.Nominated && entry.State == "succeeded" {
			nominatedRTT = entry.CurrentRoundTripTime * 1000 // convert to ms
			hasNominated = true
			break
		}
		if entry.Nominated && !hasNominated {
			nominatedRTT = entry.CurrentRoundTripTime * 1000
			hasNominated = true
		} else if entry.State == "succeeded" && entry.CurrentRoundTripTime > 0 && fallbackRTT == 0 {
			fallbackRTT = entry.CurrentRoundTripTime * 1000
		}
	}
	if !hasNominated && fallbackRTT > 0 {
		nominatedRTT = fallbackRTT
	}
	report.AudioRTTMs = nominatedRTT

	var totalJitter float64
	var totalAudioLevel float64
	var inboundCount int

	// 2. Second pass: extract audio streams
	for _, entry := range raw.Stats {
		if entry.Type != "inbound-rtp" && entry.Type != "outbound-rtp" {
			continue
		}
		var isAudio bool
		if entry.Kind != "" || entry.MediaType != "" {
			isAudio = entry.Kind == "audio" || entry.MediaType == "audio"
		} else {
			isAudio = strings.Contains(entry.ID, "A")
		}

		if !isAudio {
			continue
		}

		stream := AudioStreamStats{
			ID:                      entry.ID,
			Type:                    entry.Type,
			Kind:                    "audio",
			SSRC:                    entry.SSRC,
			Timestamp:               entry.Timestamp,
			PacketsSent:             entry.PacketsSent,
			PacketsReceived:         entry.PacketsReceived,
			PacketsLost:             entry.PacketsLost,
			BytesSent:               entry.BytesSent,
			BytesReceived:           entry.BytesReceived,
			Jitter:                  entry.Jitter,
			JitterBufferDelay:       entry.JitterBufferDelay,
			JitterBufferEmittedCount: entry.JitterBufferEmittedCount,
			ConcealedSamples:        entry.ConcealedSamples,
			SilentConcealedSamples:  entry.SilentConcealedSamples,
			ConcealmentEvents:       entry.ConcealmentEvents,
			AudioLevel:              entry.AudioLevel,
			TotalSamplesReceived:    entry.TotalSamplesReceived,
			TotalAudioEnergy:        entry.TotalAudioEnergy,
			AudioRTTMs:              nominatedRTT,
		}

		if entry.Type == "inbound-rtp" {
			report.InboundStreams = append(report.InboundStreams, stream)
			report.TotalPacketsReceived += entry.PacketsReceived
			report.TotalPacketsLost += entry.PacketsLost
			report.TotalBytesReceived += entry.BytesReceived
			report.TotalConcealedSamples += entry.ConcealedSamples
			totalJitter += entry.Jitter
			totalAudioLevel += entry.AudioLevel
			inboundCount++
		} else if entry.Type == "outbound-rtp" {
			report.OutboundStreams = append(report.OutboundStreams, stream)
			report.TotalPacketsSent += entry.PacketsSent
			report.TotalBytesSent += entry.BytesSent
		}
	}

	if inboundCount > 0 {
		report.AvgJitter = totalJitter / float64(inboundCount)
		report.AvgAudioLevel = totalAudioLevel / float64(inboundCount)
	}

	return report
}
