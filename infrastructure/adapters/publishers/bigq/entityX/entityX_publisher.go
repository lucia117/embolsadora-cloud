package entityX

// EntityXPublisher handles publishing messages to BigQ for EntityX
type EntityXPublisher struct {
	// Add BigQ client dependencies here
}

// NewEntityXPublisher creates a new instance of EntityXPublisher
func NewEntityXPublisher() *EntityXPublisher {
	return &EntityXPublisher{}
}

// Publish sends a message to BigQ queue
func (p *EntityXPublisher) Publish(message interface{}) error {
	// Add BigQ publish implementation here
	return nil
}
