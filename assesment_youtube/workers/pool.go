package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Executor interface {
	Execute() error
	OnError(error)
}

type Pool struct {
	numWorkers    int
	tasks         chan Executor
	start         sync.Once
	stop          sync.Once
	quit          chan struct{}
	taskCompleted chan bool
}

func NewPool(numWorkers int, taskChanSize int) (*Pool, error) {
	if numWorkers <= 0 {
		return nil, errors.New("invalid number of workers")
	}

	if taskChanSize <= 0 {
		return nil, errors.New("invalid task channel size")
	}
	return &Pool{
		numWorkers:    numWorkers,
		tasks:         make(chan Executor, taskChanSize),
		start:         sync.Once{},
		stop:          sync.Once{},
		quit:          make(chan struct{}),
		taskCompleted: make(chan bool),
	}, nil
}

func (p *Pool) Start(ctx context.Context) {
	p.start.Do(func() {
		p.startWorker(ctx)
	})
}

func (p *Pool) Stop() {
	p.stop.Do(func() {
		close(p.quit)
	})
}

func (p *Pool) AddTask(t Executor) {
	select {
	case p.tasks <- t:
	case <-p.quit:
	}
}

func (p *Pool) AddTaskNonBlocking(t Executor) {
	go func() {
		p.tasks <- t
	}()
}

func (p *Pool) TasksCompleted() <-chan bool {
	return p.taskCompleted
}

func (p *Pool) startWorker(ctx context.Context) {
	for i := 0; i < p.numWorkers; i++ {
		go func(workerNumber int) {
			fmt.Printf("Worker %d started\n", workerNumber)
			for {
				select {
				case <-ctx.Done():
					return
				case <-p.quit:
					return
				case task, ok := <-p.tasks:
					if !ok {
						return
					}
					if err := task.Execute(); err != nil {
						task.OnError(err)
					}
					/*go func() {
						p.taskCompleted <- true
					}()*/
					p.taskCompleted <- true
					fmt.Printf("Worker number %d finished a task\n", workerNumber)
				}
			}
		}(i)
	}
}
