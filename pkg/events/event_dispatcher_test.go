package events

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type TestEvent struct {
	Name     string
	Payload  any
}

func (te *TestEvent) GetName() string {
	return te.Name
}

func (te *TestEvent) GetPayload() any {
	return te.Payload
}

func (te *TestEvent) GetDateTime() time.Time {
	return time.Now()
}

type TestEventHandler struct {
	ID int
}

func (teh *TestEventHandler) Handle(event EventInterface, wg *sync.WaitGroup) {}

type EventDispatcherTestSuite struct {
	suite.Suite
	event TestEvent
	event2 TestEvent
	handler TestEventHandler
	handler2 TestEventHandler
	handler3 TestEventHandler
	EventDispatcher *EventDispatcher
}

func (s *EventDispatcherTestSuite) SetupTest() {
	s.EventDispatcher = NewEventDispatcher()
	s.handler = TestEventHandler{ID: 1}
	s.handler2 = TestEventHandler{ID: 2}
	s.handler3 = TestEventHandler{ID: 3}
	s.event = TestEvent{
		Name: "test_event",
		Payload: "test_payload",
	}
	s.event2 = TestEvent{
		Name: "test_event2",
		Payload: "test_payload2",
	}
}

func (s *EventDispatcherTestSuite) TestEventDispatcher_Register() {
	err := s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.Nil(err)
	s.Equal(1, len(s.EventDispatcher.handlers[s.event.GetName()]))
	
	err = s.EventDispatcher.Register(s.event.GetName(), &s.handler2)
	s.Nil(err)
	s.Equal(2, len(s.EventDispatcher.handlers[s.event.GetName()]))

	assert.Equal(s.T(), &s.handler, s.EventDispatcher.handlers[s.event.GetName()][0])
	assert.Equal(s.T(), &s.handler2, s.EventDispatcher.handlers[s.event.GetName()][1])


}

func (s *EventDispatcherTestSuite) TestEventDispatcher_Register_DuplicateHandler() {
	err := s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.Nil(err)
	err = s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.NotNil(err)
	s.Equal("handler already registered for event", err.Error())
	s.Equal(1, len(s.EventDispatcher.handlers[s.event.GetName()]))
}

func (s *EventDispatcherTestSuite) TestEventDispatcher_Clear() {
	err := s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.Nil(err)
	err = s.EventDispatcher.Register(s.event.GetName(), &s.handler2)
	s.Nil(err)
	err = s.EventDispatcher.Register(s.event2.GetName(), &s.handler3)
	s.Nil(err)

	s.Equal(2, len(s.EventDispatcher.handlers[s.event.GetName()]))
	s.Equal(1, len(s.EventDispatcher.handlers[s.event2.GetName()]))

	s.EventDispatcher.Clear()


	s.Equal(0, len(s.EventDispatcher.handlers[s.event.GetName()]))
	s.Equal(0, len(s.EventDispatcher.handlers[s.event2.GetName()]))
}

func (s *EventDispatcherTestSuite) TestEventDispatcher_Has() {
	err := s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.Nil(err)
	err = s.EventDispatcher.Register(s.event.GetName(), &s.handler2)
	s.Nil(err)

	has := s.EventDispatcher.Has(s.event.GetName(), &s.handler)
	s.True(has)

	has = s.EventDispatcher.Has(s.event.GetName(), &s.handler2)
	s.True(has)

	has = s.EventDispatcher.Has(s.event.GetName(), &s.handler3)
	s.False(has)

	has = s.EventDispatcher.Has(s.event2.GetName(), &s.handler3)
	s.False(has)
}


type MockHandler struct {
	mock.Mock
}

func (m *MockHandler) Handle(event EventInterface, wg *sync.WaitGroup) {
	m.Called(event)
	wg.Done()
}
func (s *EventDispatcherTestSuite) TestEventDispatcher_Dispatch() {
	eh := &MockHandler{}
	eh.On("Handle", &s.event)
	s.EventDispatcher.Register(s.event.GetName(), eh)
	s.EventDispatcher.Dispatch(&s.event)
	eh.AssertExpectations(s.T())
	eh.AssertNumberOfCalls(s.T(), "Handle", 1)
}

func (s *EventDispatcherTestSuite) TestEventDispatcher_Remove() {
	err := s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.Nil(err)
	err = s.EventDispatcher.Register(s.event.GetName(), &s.handler2)
	s.Nil(err)

	has := s.EventDispatcher.Has(s.event.GetName(), &s.handler)
	s.True(has)

	err = s.EventDispatcher.Remove(s.event.GetName(), &s.handler)
	s.Nil(err)
	
	has = s.EventDispatcher.Has(s.event.GetName(), &s.handler)
	s.False(has)
}

func (s *EventDispatcherTestSuite) TestEventDispatcher_Remove_HandlerNotFound() {
	err := s.EventDispatcher.Register(s.event.GetName(), &s.handler)
	s.Nil(err)

	err = s.EventDispatcher.Remove(s.event.GetName(), &s.handler2)
	s.NotNil(err)
	s.Equal("handler not found for event", err.Error())

	err = s.EventDispatcher.Remove(s.event2.GetName(), &s.handler)
	s.NotNil(err)
	s.Equal("handler not found for event", err.Error())
}


func TestSuite(t *testing.T) {
	suite.Run(t, new(EventDispatcherTestSuite))
}