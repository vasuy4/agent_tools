package airline

import (
	"context"
	"errors"

	projecttools "ai_agent_tools_mcp/internal/tools"
)

// ErrCancellationConfirmationRequired возвращается,
// когда модель пытается отменить бронирование
// до явного подтверждения пользователя.
var ErrCancellationConfirmationRequired = errors.New("для отмены нужен отдельный явный ответ пользователя с подтверждением")

type getBookingInput struct {
	BookingID string `json:"booking_id"`
}

type searchFlightsInput struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Date        string `json:"date"`
}

type cancelBookingInput struct {
	BookingID string `json:"booking_id"`
}

// NewTools возвращает набор airline-инструментов для основного чат-примера.
func NewTools(repo *Repository, consumeApproval func(bookingID string) bool) []projecttools.Tool {
	return []projecttools.Tool{
		projecttools.NewTypedTool(
			"get_booking",
			"Получает текущее состояние бронирования по его идентификатору.",
			projecttools.ObjectSchema(
				map[string]any{
					"booking_id": projecttools.StringField("Идентификатор бронирования, например BKG-123."),
				},
				"booking_id",
			),
			func(_ context.Context, input getBookingInput) (any, error) {
				return repo.GetBooking(input.BookingID)
			},
		),
		projecttools.NewTypedTool(
			"search_flights",
			"Ищет доступные рейсы по направлению и дате.",
			projecttools.ObjectSchema(
				map[string]any{
					"origin":      projecttools.StringField("Код аэропорта вылета, например HEL."),
					"destination": projecttools.StringField("Код аэропорта прилёта, например AMS."),
					"date":        projecttools.StringField("Дата рейса в формате YYYY-MM-DD."),
				},
				"origin",
				"destination",
				"date",
			),
			func(_ context.Context, input searchFlightsInput) (any, error) {
				return repo.SearchFlights(input.Origin, input.Destination, input.Date), nil
			},
		),
		projecttools.NewTypedTool(
			"cancel_booking",
			"Отменяет бронирование. Инструмент можно вызывать только после явного подтверждения пользователя.",
			projecttools.ObjectSchema(
				map[string]any{
					"booking_id": projecttools.StringField("Идентификатор бронирования, которое нужно отменить."),
				},
				"booking_id",
			),
			func(_ context.Context, input cancelBookingInput) (any, error) {
				if consumeApproval == nil || !consumeApproval(input.BookingID) {
					return nil, ErrCancellationConfirmationRequired
				}

				return repo.CancelBooking(input.BookingID)
			},
		),
	}
}
