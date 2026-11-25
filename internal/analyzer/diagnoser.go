package analyzer

import (
	"fmt"

	"rtc-log-analyzer/internal/domain"
)

// DiagnoseUser generates 5 quantitative diagnostic Q&As explaining a user's WebRTC audio quality.
func DiagnoseUser(summary domain.UserAudioSummary, timeline []domain.MinuteAudioMetric) []domain.DiagnosisQA {
	return []domain.DiagnosisQA{
		diagnoseOverall(summary),
		diagnosePacketLossAndConcealment(summary),
		diagnoseLatencyAndBitrate(summary, timeline),
		diagnoseAudioSignalAndMic(summary),
		diagnoseDirectionAndWorstMinute(summary, timeline),
	}
}

// DiagnoseMeeting aggregates user summaries to produce meeting-wide scores and cross-user diagnosis.
func DiagnoseMeeting(meetingID string, users []domain.UserAnalysisResult) domain.MeetingDiagnosisReport {
	report := domain.MeetingDiagnosisReport{
		MeetingID: meetingID,
		UserCount: len(users),
		Users:     make([]domain.UserAudioSummary, 0, len(users)),
	}
	if len(users) == 0 {
		return report
	}

	var sumMOS, sumScore float64
	var validUsers, degradedUsers, highRTTUsers, emptyUsers int

	for _, u := range users {
		report.Users = append(report.Users, u.Summary)
		if u.Summary.SnapshotCount == 0 {
			emptyUsers++
			continue
		}
		validUsers++
		sumMOS += u.Summary.MOS
		sumScore += u.Summary.Scores.AverageScore
		if u.Summary.MOS < 3.5 || u.Summary.Scores.AverageScore < 70 {
			degradedUsers++
		}
		if u.Summary.AvgRTTMs > 150 || u.Summary.MaxRTTMs > 250 {
			highRTTUsers++
		}
	}

	if validUsers > 0 {
		report.AvgMOS = round2(sumMOS / float64(validUsers))
		report.AvgScore100 = round2(sumScore / float64(validUsers))
	}

	overallStatus := "critical"
	overallAnswer := "Không có dữ liệu hợp lệ nào trong cuộc họp để đánh giá."
	if validUsers > 0 {
		overallStatus = ratingStatus(report.AvgMOS)
		overallAnswer = fmt.Sprintf("%s (MOS: %.2f/4.5, Điểm tổng hợp: %.1f/100).", ratingLabel(report.AvgMOS), report.AvgMOS, report.AvgScore100)
	}

	scopeAnswer := "Toàn bộ người tham gia có dữ liệu đều ổn định."
	scopeStatus := "good"
	if validUsers == 0 {
		scopeAnswer = "Tất cả file log của cuộc họp không có dữ liệu stats hợp lệ."
		scopeStatus = "critical"
	} else if degradedUsers == validUsers && validUsers > 1 {
		scopeAnswer = "Tất cả người tham gia đều suy giảm chất lượng — khả năng cao do sự cố phía server SFU hoặc đường truyền chung."
		scopeStatus = "critical"
	} else if degradedUsers > 0 || emptyUsers > 0 {
		scopeAnswer = fmt.Sprintf("Có %d/%d người dùng gặp suy giảm chất lượng và %d/%d file log thiếu dữ liệu.", degradedUsers, len(users), emptyUsers, len(users))
		scopeStatus = "warning"
	}

	report.Diagnosis = []domain.DiagnosisQA{
		{
			ID:       "meeting_overall",
			Question: "1. Chất lượng âm thanh trung bình toàn cuộc họp đạt mức nào?",
			Status:   overallStatus,
			Answer:   overallAnswer,
			Evidence: fmt.Sprintf("ValidUsers=%d/%d, AvgMOS=%.2f, AvgScore=%.1f", validUsers, len(users), report.AvgMOS, report.AvgScore100),
		},
		{
			ID:       "meeting_scope",
			Question: "2. Sự cố chất lượng (nếu có) mang tính cục bộ từng user hay diện rộng cả phòng?",
			Status:   scopeStatus,
			Answer:   scopeAnswer,
			Evidence: fmt.Sprintf("DegradedUsers=%d/%d, HighRTTUsers=%d/%d, EmptyLogs=%d", degradedUsers, validUsers, highRTTUsers, validUsers, emptyUsers),
		},
	}

	return report
}

func diagnoseOverall(s domain.UserAudioSummary) domain.DiagnosisQA {
	if s.SnapshotCount == 0 {
		return domain.DiagnosisQA{
			ID:       "overall_quality",
			Question: "1. Chất lượng âm thanh tổng quan của người dùng đạt mức nào?",
			Status:   "critical",
			Answer:   "Không đủ dữ liệu để đánh giá (0 snapshot hợp lệ trong file log).",
			Evidence: "Snapshots=0 | Minutes=0",
		}
	}
	status := ratingStatus(s.MOS)
	return domain.DiagnosisQA{
		ID:       "overall_quality",
		Question: "1. Chất lượng âm thanh tổng quan của người dùng đạt mức nào?",
		Status:   status,
		Answer:   fmt.Sprintf("Mức %s với MOS %.2f/4.5 và điểm trung bình %.1f/100.", ratingLabel(s.MOS), s.MOS, s.Scores.AverageScore),
		Evidence: fmt.Sprintf("MOS=%.2f | AvgScore=%.1f/100 | Snapshots=%d | Minutes=%d", s.MOS, s.Scores.AverageScore, s.SnapshotCount, s.TotalMinutes),
	}
}

func diagnosePacketLossAndConcealment(s domain.UserAudioSummary) domain.DiagnosisQA {
	if s.SnapshotCount == 0 {
		return domain.DiagnosisQA{
			ID:       "packet_loss_concealment",
			Question: "2. Âm thanh có bị giật lag, mất gói hoặc méo tiếng không?",
			Status:   "info",
			Answer:   "Chưa có dữ liệu RTP stats để đánh giá mất gói hoặc nội suy âm thanh.",
			Evidence: "Snapshots=0",
		}
	}
	status := "good"
	answer := "Âm thanh mượt mà, không ghi nhận mất gói hay méo tiếng đáng kể."

	if s.AvgPacketLossRatePct >= 5.0 || s.AvgActiveConcealmentRatePct >= 5.0 {
		status = "critical"
		answer = fmt.Sprintf("Âm thanh bị suy giảm rõ rệt do rớt gói (%.2f%%) hoặc phải nội suy bù tiếng (%.2f%%).", s.AvgPacketLossRatePct, s.AvgActiveConcealmentRatePct)
	} else if s.AvgPacketLossRatePct >= 1.0 || s.AvgActiveConcealmentRatePct >= 1.5 || s.AvgJitterMs >= 30.0 {
		status = "warning"
		answer = fmt.Sprintf("Có hiện tượng giật nhẹ (Packet Loss: %.2f%%, Jitter: %.2f ms, Active Concealment: %.2f%%).", s.AvgPacketLossRatePct, s.AvgJitterMs, s.AvgActiveConcealmentRatePct)
	}

	return domain.DiagnosisQA{
		ID:       "packet_loss_concealment",
		Question: "2. Âm thanh có bị giật lag, mất gói hoặc méo tiếng không?",
		Status:   status,
		Answer:   answer,
		Evidence: fmt.Sprintf("PacketsLost=%d/%d (%.2f%%) | Jitter=%.2fms | JBDelay=%.2fms | Concealed=%d (Silent=%d) | Events=%d",
			s.TotalPacketsLost, s.TotalPacketsReceived+s.TotalPacketsLost, s.AvgPacketLossRatePct,
			s.AvgJitterMs, s.AvgJitterBufferDelayMs, s.TotalConcealedSamples, s.TotalSilentConcealedSamples, s.TotalConcealmentEvents),
	}
}

func diagnoseLatencyAndBitrate(s domain.UserAudioSummary, timeline []domain.MinuteAudioMetric) domain.DiagnosisQA {
	if s.SnapshotCount == 0 {
		return domain.DiagnosisQA{
			ID:       "network_latency_bitrate",
			Question: "3. Đường truyền mạng (RTT) và băng thông âm thanh có ổn định không?",
			Status:   "info",
			Answer:   "Chưa có dữ liệu candidate-pair/RTP để đo độ trễ mạng và băng thông.",
			Evidence: "Snapshots=0",
		}
	}
	status := "good"
	answer := fmt.Sprintf("Đường truyền mạng ổn định với độ trễ trung bình %.1f ms (tối đa %.1f ms).", s.AvgRTTMs, s.MaxRTTMs)

	maxRTTMinute := 0
	for _, m := range timeline {
		if m.MaxRTTMs == s.MaxRTTMs && s.MaxRTTMs > 0 {
			maxRTTMinute = m.MinuteIndex
			break
		}
	}

	if s.AvgRTTMs >= 250 || s.MaxRTTMs >= 400 {
		status = "critical"
		answer = fmt.Sprintf("Độ trễ mạng cao (Avg RTT: %.1f ms, Max RTT: %.1f ms tại phút %d), dễ gây trễ thoại.", s.AvgRTTMs, s.MaxRTTMs, maxRTTMinute)
	} else if s.AvgRTTMs >= 120 || s.MaxRTTMs >= 180 {
		status = "warning"
		answer = fmt.Sprintf("Mạng có thời điểm tăng độ trễ (Avg RTT: %.1f ms, đạt đỉnh %.1f ms tại phút %d).", s.AvgRTTMs, s.MaxRTTMs, maxRTTMinute)
	}

	return domain.DiagnosisQA{
		ID:       "network_latency_bitrate",
		Question: "3. Đường truyền mạng (RTT) và băng thông âm thanh có ổn định không?",
		Status:   status,
		Answer:   answer,
		Evidence: fmt.Sprintf("AvgRTT=%.1fms | MaxRTT=%.1fms (phút %d) | InBitrate=%.1fkbps (%d bytes) | OutBitrate=%.1fkbps (%d bytes)",
			s.AvgRTTMs, s.MaxRTTMs, maxRTTMinute, s.AvgInboundBitrateKbps, s.TotalBytesReceived, s.AvgOutboundBitrateKbps, s.TotalBytesSent),
	}
}

func diagnoseAudioSignalAndMic(s domain.UserAudioSummary) domain.DiagnosisQA {
	status := "good"
	answer := "Tín hiệu micro gửi đi và âm thanh nhận về đều có năng lượng hoạt động bình thường."

	if s.TotalPacketsSent == 0 && s.TotalPacketsReceived == 0 {
		status = "critical"
		answer = "Không có gói tin âm thanh nào được gửi hoặc nhận (người dùng có thể chưa kết nối media)."
	} else if s.TotalPacketsSent == 0 {
		status = "warning"
		answer = "Chiều gửi không có gói tin nào (người dùng tắt micro suốt phiên hoặc chỉ nghe)."
	} else if s.TotalAudioEnergy == 0 && s.AvgAudioLevel == 0 {
		status = "warning"
		answer = "Có gói tin truyền đi/về nhưng mức năng lượng âm thanh (TotalAudioEnergy & AudioLevel) bằng 0 (âm thanh tĩnh/mute)."
	} else if s.TotalSilentConcealedSamples > 0 && float64(s.TotalSilentConcealedSamples) > float64(s.TotalSamplesReceived)*0.5 {
		status = "info"
		answer = fmt.Sprintf("Có tín hiệu trao đổi, tuy nhiên phần lớn mẫu nhận là khoảng lặng do đối phương ít nói/mute (SilentConcealed: %.1f%%).",
			safeDiv(float64(s.TotalSilentConcealedSamples), float64(s.TotalSamplesReceived))*100.0)
	}

	return domain.DiagnosisQA{
		ID:       "mic_and_energy",
		Question: "4. Micro và mức năng lượng âm thanh có hoạt động bình thường không?",
		Status:   status,
		Answer:   answer,
		Evidence: fmt.Sprintf("PacketsSent=%d | PacketsRecv=%d | AvgAudioLevel=%.6f | TotalAudioEnergy=%.6f | TotalSamples=%d",
			s.TotalPacketsSent, s.TotalPacketsReceived, s.AvgAudioLevel, s.TotalAudioEnergy, s.TotalSamplesReceived),
	}
}

func diagnoseDirectionAndWorstMinute(s domain.UserAudioSummary, timeline []domain.MinuteAudioMetric) domain.DiagnosisQA {
	if len(timeline) == 0 {
		return domain.DiagnosisQA{
			ID:       "direction_and_bottleneck",
			Question: "5. Vấn đề chính (nếu có) nằm ở chiều gửi/nhận nào và thời điểm nào?",
			Status:   "info",
			Answer:   "Chưa đủ dữ liệu chuỗi thời gian để xác định thời điểm suy giảm.",
			Evidence: "Timeline=0",
		}
	}

	worst := timeline[0]
	for _, m := range timeline[1:] {
		if m.Scores.AverageScore < worst.Scores.AverageScore {
			worst = m
		}
	}

	direction := "Cả chiều gửi (Uplink) và chiều nhận (Downlink) đều ổn định."
	status := "good"
	if s.TotalPacketsSent == 0 && s.TotalPacketsReceived > 0 {
		direction = "Người dùng chỉ hoạt động ở chiều nhận (Downlink); chiều gửi (Uplink) không phát gói tin."
		status = "info"
	} else if s.AvgPacketLossRatePct > 1.0 || s.AvgActiveConcealmentRatePct > 1.5 {
		direction = "Ghi nhận suy hao chủ yếu trên chiều nhận âm thanh (Inbound Downlink)."
		status = "warning"
	}

	return domain.DiagnosisQA{
		ID:       "direction_and_bottleneck",
		Question: "5. Điểm yếu nằm ở chiều gửi/nhận nào và phút nào chất lượng thấp nhất?",
		Status:   status,
		Answer:   fmt.Sprintf("%s Phút có điểm thấp nhất là phút %d (Score: %.1f/100, MOS: %.2f).", direction, worst.MinuteIndex, worst.Scores.AverageScore, worst.MOS),
		Evidence: fmt.Sprintf("WorstMinute=%d | Score=%.1f | MOS=%.2f | RTT=%.1fms | Loss=%.2f%%",
			worst.MinuteIndex, worst.Scores.AverageScore, worst.MOS, worst.AudioRTTMs, worst.PacketLossRatePct),
	}
}

func ratingStatus(mos float64) string {
	switch {
	case mos >= 3.8:
		return "good"
	case mos >= 3.0:
		return "warning"
	default:
		return "critical"
	}
}

func ratingLabel(mos float64) string {
	switch {
	case mos >= 4.2:
		return "Tuyệt vời"
	case mos >= 3.8:
		return "Tốt"
	case mos >= 3.3:
		return "Khá"
	case mos >= 2.8:
		return "Trung bình (Có suy giảm)"
	default:
		return "Kém"
	}
}
