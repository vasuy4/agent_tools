package airline

import (
	"fmt"
	"sort"
)

// Repository хранит демонстрационные данные airline-сценария в памяти.
type Repository struct {
	flights  map[string]*Flight
	bookings map[string]*Booking
}

// NewInMemoryRepository создаёт заполненный тестовыми данными airline-репозиторий для демо.
func NewInMemoryRepository() *Repository {
	return &Repository{
		flights: map[string]*Flight{
			"AY001_2026-02-22": {
				FlightKey: "AY001_2026-02-22",
				From:      "HEL",
				To:        "AMS",
				Date:      "2026-02-22",
				Time:      "09:30",
				Seats:     3,
				Price:     120,
			},
			"AY101_2026-02-22": {
				FlightKey: "AY101_2026-02-22",
				From:      "HEL",
				To:        "AMS",
				Date:      "2026-02-22",
				Time:      "16:10",
				Seats:     1,
				Price:     155,
			},
		},
		bookings: map[string]*Booking{
			"BKG-123": {
				BookingID:     "BKG-123",
				FlightKey:     "AY001_2026-02-22",
				PassengerName: "Jane Doe",
				Status:        "confirmed",
			},
		},
	}
}

// GetBooking возвращает бронирование вместе со связанным рейсом.
func (r *Repository) GetBooking(bookingID string) (*BookingDetails, error) {
	booking, ok := r.bookings[bookingID]
	if !ok {
		return nil, fmt.Errorf("бронирование %s не найдено", bookingID)
	}

	details := &BookingDetails{
		BookingID:     booking.BookingID,
		FlightKey:     booking.FlightKey,
		PassengerName: booking.PassengerName,
		Status:        booking.Status,
	}

	if flight, ok := r.flights[booking.FlightKey]; ok {
		flightCopy := *flight
		details.Flight = &flightCopy
	}

	return details, nil
}

// SearchFlights ищет доступные рейсы по заданному маршруту и дате.
func (r *Repository) SearchFlights(origin, destination, date string) []Flight {
	matches := make([]Flight, 0)
	for _, flight := range r.flights {
		if flight.From == origin && flight.To == destination && flight.Date == date && flight.Seats > 0 {
			matches = append(matches, *flight)
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Time < matches[j].Time
	})

	return matches
}

// CancelBooking переводит бронирование в статус cancelled и возвращает сумму возврата.
func (r *Repository) CancelBooking(bookingID string) (*CancellationResult, error) {
	booking, ok := r.bookings[bookingID]
	if !ok {
		return nil, fmt.Errorf("бронирование %s не найдено", bookingID)
	}

	if booking.Status == "cancelled" {
		return nil, fmt.Errorf("бронирование %s уже отменено", bookingID)
	}

	refund := 0
	if flight, ok := r.flights[booking.FlightKey]; ok {
		flight.Seats++
		refund = flight.Price
	}

	booking.Status = "cancelled"

	return &CancellationResult{
		Success: true,
		Status:  booking.Status,
		Refund:  refund,
	}, nil
}
