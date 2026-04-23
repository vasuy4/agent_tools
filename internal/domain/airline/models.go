package airline

// Flight описывает один демонстрационный рейс в in-memory репозитории.
type Flight struct {
	FlightKey string `json:"flight_key"`
	From      string `json:"from"`
	To        string `json:"to"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	Seats     int    `json:"seats"`
	Price     int    `json:"price"`
}

// Booking описывает одно демонстрационное бронирование в in-memory репозитории.
type Booking struct {
	BookingID     string `json:"booking_id"`
	FlightKey     string `json:"flight_key"`
	PassengerName string `json:"passenger_name"`
	Status        string `json:"status"`
}

// BookingDetails — это payload, который возвращает инструмент get_booking.
type BookingDetails struct {
	BookingID     string  `json:"booking_id"`
	FlightKey     string  `json:"flight_key"`
	PassengerName string  `json:"passenger_name"`
	Status        string  `json:"status"`
	Flight        *Flight `json:"flight,omitempty"`
}

// CancellationResult — это payload, который возвращает cancel_booking.
type CancellationResult struct {
	Success bool   `json:"success"`
	Status  string `json:"status"`
	Refund  int    `json:"refund"`
}
