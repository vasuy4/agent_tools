package airline

import (
	"regexp"
	"strings"
)

var bookingIDPattern = regexp.MustCompile(`(?i)\b[a-z]{3}-\d+\b`)

// CancellationState хранит небольшую часть состояния диалога,
// которая нужна для применения правила "сначала подтверждение, потом отмена"
// на уровне кода, а не только prompt.
type CancellationState struct {
	pendingBookingID  string
	approvedBookingID string
}

// NewCancellationState создаёт новое состояние защиты от отмены без подтверждения.
func NewCancellationState() *CancellationState {
	return &CancellationState{}
}

// ObserveUserTurn обновляет состояние подтверждения по последнему сообщению пользователя.
func (s *CancellationState) ObserveUserTurn(userText string) {
	normalized := normalizeText(userText)

	if bookingID, ok := extractCancellationRequest(normalized); ok {
		s.pendingBookingID = bookingID
		s.approvedBookingID = ""
		return
	}

	if s.pendingBookingID == "" {
		return
	}

	if looksLikeDecline(normalized) {
		s.pendingBookingID = ""
		s.approvedBookingID = ""
		return
	}

	if looksLikeConfirmation(normalized) {
		s.approvedBookingID = s.pendingBookingID
	}
}

// ConsumeApproval возвращает true ровно один раз для подтверждённого бронирования.
func (s *CancellationState) ConsumeApproval(bookingID string) bool {
	if bookingID == "" || s.approvedBookingID != bookingID {
		return false
	}

	s.pendingBookingID = ""
	s.approvedBookingID = ""
	return true
}

func extractCancellationRequest(text string) (string, bool) {
	if !strings.Contains(text, "отмен") {
		return "", false
	}

	bookingID := bookingIDPattern.FindString(text)
	if bookingID == "" {
		return "", false
	}

	return strings.ToUpper(bookingID), true
}

func looksLikeConfirmation(text string) bool {
	if looksLikeDecline(text) {
		return false
	}

	switch {
	case text == "да":
		return true
	case strings.HasPrefix(text, "да "):
		return true
	case strings.Contains(text, "подтвержда"):
		return true
	case strings.Contains(text, "согласен"):
		return true
	case strings.Contains(text, "можно отменить"):
		return true
	case strings.Contains(text, "отменяй"):
		return true
	default:
		return false
	}
}

func looksLikeDecline(text string) bool {
	switch {
	case text == "нет":
		return true
	case strings.HasPrefix(text, "нет "):
		return true
	case strings.Contains(text, "не подтверж"):
		return true
	case strings.Contains(text, "не отмен"):
		return true
	case strings.Contains(text, "не нужно"):
		return true
	case strings.Contains(text, "не надо"):
		return true
	case strings.Contains(text, "стоп"):
		return true
	default:
		return false
	}
}

func normalizeText(text string) string {
	replacer := strings.NewReplacer(
		".", " ",
		",", " ",
		"!", " ",
		"?", " ",
		":", " ",
		";", " ",
		"\n", " ",
		"\r", " ",
	)

	normalized := strings.ToLower(strings.TrimSpace(replacer.Replace(text)))
	return strings.Join(strings.Fields(normalized), " ")
}
