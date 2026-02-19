package service

type Onservice struct {
}

func NewOneService() *Onservice {
	return &Onservice{}
}

func (s *Onservice) GetUserNameByID(id string) (string, error) {
	// Simulate fetching user name by ID from a database or external service
	if id == "123" {
		return "John Doe", nil
	}
	return "", nil // Return empty string and no error if user not found
}

func (s *Onservice) GetUserEmailByID(id string) (string, error) {
	// Simulate fetching user email by ID from a database or external service
	if id == "123" {
		return "john.doe@example.com", nil
	}
	return "", nil // Return empty string and no error if user not found
}
