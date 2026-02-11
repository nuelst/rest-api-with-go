package app

import (
	"context"
	"database/sql"
)

type EventCollector interface {
	Collect(events []interface{})
	GetEvents() []interface{}
}

type BaseUnitOfWorkContext[TRepos any] struct {
	Repos  TRepos
	Events EventCollector
}

type BaseUnitOfWork[TRepos any] interface {
	Run(ctx context.Context, fn func(ctx *BaseUnitOfWorkContext[TRepos]) error) error
}

type eventCollector struct {
	events []interface{}
}

func NewEventCollector() EventCollector {
	return &eventCollector{
		events: make([]interface{}, 0),
	}
}

func (ec *eventCollector) Collect(events []interface{}) {
	ec.events = append(ec.events, events...)
}

func (ec *eventCollector) GetEvents() []interface{} {
	return ec.events
}

type sqlUnitOfWork[TRepos any] struct {
	db                *sql.DB
	repositoryFactory func(*sql.Tx) TRepos
}

func NewSQLUnitOfWork[TRepos any](
	db *sql.DB,
	repositoryFactory func(*sql.Tx) TRepos,
) BaseUnitOfWork[TRepos] {
	return &sqlUnitOfWork[TRepos]{
		db:                db,
		repositoryFactory: repositoryFactory,
	}
}

func (uow *sqlUnitOfWork[TRepos]) Run(
	ctx context.Context,
	fn func(ctx *BaseUnitOfWorkContext[TRepos]) error,
) error {
	tx, err := uow.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	repos := uow.repositoryFactory(tx)
	eventCollector := NewEventCollector()

	uowCtx := &BaseUnitOfWorkContext[TRepos]{
		Repos:  repos,
		Events: eventCollector,
	}

	if err := fn(uowCtx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// TODO: Emit events after commit
	// events := eventCollector.GetEvents()
	// emitEvents(events)

	return nil
}
