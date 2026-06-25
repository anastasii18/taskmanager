package service

import (
	"time"

	"github.com/sony/gobreaker"
)

type EmailService interface {
	SendInvite(email string, teamName string) error
}

type emailServiceImpl struct {
	cb *gobreaker.CircuitBreaker
}

func NewEmailService() EmailService {
	settings := gobreaker.Settings{
		Name:        "EmailService",
		MaxRequests: 3,                // Сколько запросов разрешено в состоянии "полуоткрыт"
		Interval:    5 * time.Second,  // Период сброса счетчиков
		Timeout:     30 * time.Second, // Как долго ждать в состоянии "открыт" (разорванная цепь)
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// Разрываем цепь, если было 5 ошибок подряд
			return counts.ConsecutiveFailures > 5
		},
	}

	return &emailServiceImpl{
		cb: gobreaker.NewCircuitBreaker(settings),
	}
}

func (s *emailServiceImpl) SendInvite(email string, teamName string) error {
	_, err := s.cb.Execute(func() (interface{}, error) {
		// --- Эмуляция вызова внешнего API ---
		// Здесь будет реальный HTTP запрос к Email-провайдеру
		return nil, mockExternalEmailCall(email)
	})
	return err
}

func mockExternalEmailCall(email string) error {
	// Тут логика вызова API
	return nil
}
