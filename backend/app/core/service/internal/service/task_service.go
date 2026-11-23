package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/Mikdad-Force/Ghost/app/core/service/internal/data"

	taskV1 "github.com/Mikdad-Force/Ghost/api/gen/go/task/service/v1"

	"github.com/Mikdad-Force/Ghost/pkg/task"
)

// TaskScheduler task scheduling interface
type TaskScheduler interface {
	TaskTypeExists(taskType string) bool
	GetRegisteredTaskTypes() []string

	NewTask(typeName string, msg any, opts ...asynq.Option) error
	NewWaitResultTask(typeName string, msg any, opts ...asynq.Option) error
	NewPeriodicTask(cronSpec, typeName string, msg any, opts ...asynq.Option) (string, error)

	RemovePeriodicTask(id string) error
	RemoveAllPeriodicTask()
}

// TaskService task service
type TaskService struct {
	taskV1.UnimplementedTaskServiceServer

	log *log.Helper

	taskScheduler TaskScheduler

	userRepo data.UserRepo
	taskRepo *data.TaskRepo
}

func NewTaskService(
	ctx *bootstrap.Context,
	taskRepo *data.TaskRepo,
	userRepo data.UserRepo,
) *TaskService {
	svc := &TaskService{
		log:      ctx.NewLoggerHelper("task/service/core-service"),
		taskRepo: taskRepo,
		userRepo: userRepo,
	}

	return svc
}

func (s *TaskService) RegisterTaskScheduler(taskScheduler TaskScheduler) {
	s.taskScheduler = taskScheduler
}

func (s *TaskService) List(ctx context.Context, req *paginationV1.PagingRequest) (*taskV1.ListTaskResponse, error) {
	return s.taskRepo.List(ctx, req)
}

func (s *TaskService) Get(ctx context.Context, req *taskV1.GetTaskRequest) (*taskV1.Task, error) {
	return s.taskRepo.Get(ctx, req)
}

func (s *TaskService) ListTaskTypeName(_ context.Context, _ *emptypb.Empty) (*taskV1.ListTaskTypeNameResponse, error) {
	// return unavailable when taskScheduler is not injected, to avoid a nil dereference panic
	if s.taskScheduler == nil {
		return nil, taskV1.ErrorServiceUnavailable("task scheduler is not available")
	}
	typeNames := s.taskScheduler.GetRegisteredTaskTypes()
	return &taskV1.ListTaskTypeNameResponse{
		TypeNames: typeNames,
	}, nil
}

func (s *TaskService) Create(ctx context.Context, req *taskV1.CreateTaskRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, taskV1.ErrorBadRequest("invalid parameter")
	}

	// Task type and name must be validated server-side to prevent empty type_name/cron_spec from entering the scheduler and causing
	// registration failure or registration with an empty name overwriting each other
	if err := validateTaskFields(req.Data); err != nil {
		return nil, err
	}

	var t *taskV1.Task
	var err error
	if t, err = s.taskRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	if err = s.startTask(t); err != nil {
		s.log.Error(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *TaskService) Update(ctx context.Context, req *taskV1.UpdateTaskRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, taskV1.ErrorBadRequest("invalid parameter")
	}

	// Task type and name must be validated server-side to prevent empty type_name/cron_spec from entering the scheduler and causing
	// registration failure or registration with an empty name overwriting each other
	if err := validateTaskFields(req.Data); err != nil {
		return nil, err
	}

	// get the task before update, to determine whether the scheduler has a running registration
	oldTask, _ := s.taskRepo.Get(ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: req.GetId()}})

	var t *taskV1.Task
	var err error
	if t, err = s.taskRepo.Update(ctx, req); err != nil {

		return nil, err
	}

	// if the update result is empty, do not access its fields further, to avoid a nil dereference
	if t == nil {
		return &emptypb.Empty{}, nil
	}

	// first remove the old registration from the scheduler (if any), to avoid it still running when disabled or duplicate registration when enabled.
	// call RemovePeriodicTask directly to bypass the enable guard inside stopTask,
	// because oldTask may already be disabled but its registration may still remain in the scheduler.
	if oldTask != nil && oldTask.GetType() == taskV1.Task_PERIODIC && oldTask.GetTypeName() != "" {
		if removeErr := s.taskScheduler.RemovePeriodicTask(oldTask.GetTypeName()); removeErr != nil {
			s.log.Warnf("Failed to remove old scheduled-task registration[%s]: %v", oldTask.GetTypeName(), removeErr)
		}
	}

	// decide whether to restart based on the updated enable state
	if err = s.startTask(t); err != nil {
		s.log.Error(err)
	}

	return &emptypb.Empty{}, nil
}

// validateTaskFields validate required task fields: type_name is always required; scheduled tasks also need cron_spec.
// prevent empty values from entering the scheduler, causing registration failure or empty-name overwrites.
func validateTaskFields(t *taskV1.Task) error {
	if t == nil {
		return taskV1.ErrorBadRequest("invalid parameter")
	}
	if t.GetTypeName() == "" {
		return taskV1.ErrorBadRequest("type_name is required")
	}
	if t.GetType() == taskV1.Task_PERIODIC && t.GetCronSpec() == "" {
		return taskV1.ErrorBadRequest("cron_spec is required for periodic task")
	}
	return nil
}

func (s *TaskService) Delete(ctx context.Context, req *taskV1.DeleteTaskRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, taskV1.ErrorBadRequest("invalid request")
	}
	var err error
	var t *taskV1.Task
	if t, err = s.taskRepo.Get(ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: req.GetId()}}); err != nil {
		return nil, err
	}

	if err = s.taskRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	if t != nil {
		_ = s.stopTask(t)
	}

	return &emptypb.Empty{}, nil
}

// ControlTask control scheduled tasks
func (s *TaskService) ControlTask(ctx context.Context, req *taskV1.ControlTaskRequest) (*emptypb.Empty, error) {
	t, err := s.taskRepo.Get(ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: req.GetTypeName()}})
	if err != nil {
		s.log.Errorf("Failed to get task[%s]", err.Error())
		return nil, err
	}

	switch req.GetControlType() {
	case taskV1.ControlTaskRequest_Restart:
		if err = s.stopTask(t); err != nil {
			return nil, err
		}

		if err = s.startTask(t); err != nil {
			return nil, err
		}

	case taskV1.ControlTaskRequest_Stop:
		err = s.stopTask(t)
		return nil, err

	case taskV1.ControlTaskRequest_Start:
		err = s.startTask(t)
		return nil, err

	default:
		return nil, taskV1.ErrorBadRequest("unknown control type: %v", req.GetControlType())
	}

	return &emptypb.Empty{}, nil
}

// StopAllTask stop all scheduled tasks
func (s *TaskService) StopAllTask(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if s.taskScheduler == nil {
		return nil, taskV1.ErrorServiceUnavailable("task scheduler is not available")
	}
	s.stopAllTask(ctx)
	return &emptypb.Empty{}, nil
}

// StartAllTask start all scheduled tasks
func (s *TaskService) StartAllTask(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	_, err := s.startAllTask(ctx)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// RestartAllTask restart all scheduled tasks
func (s *TaskService) RestartAllTask(ctx context.Context, _ *emptypb.Empty) (*taskV1.RestartAllTaskResponse, error) {
	if s.taskScheduler == nil {
		return nil, taskV1.ErrorServiceUnavailable("task scheduler is not available")
	}
	// stop tasks within the current context (tenant) scope
	s.stopAllTask(ctx)

	// restart tasks within the current context (tenant) scope
	count, err := s.startAllTask(ctx)

	return &taskV1.RestartAllTaskResponse{
		Count: count,
	}, err
}

// StartAllTask start all tasks
func (s *TaskService) startAllTask(ctx context.Context) (int32, error) {
	//_, _ = s.asynqServer.NewPeriodicTask("*/1 * * * ?", task.BackupTaskType, task.BackupTaskData{Name: "test"})

	resp, err := s.List(ctx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
	})
	if err != nil {
		s.log.Errorf("Failed to get task list[%s]", err.Error())
		return 0, err
	}

	s.log.Infof("Starting scheduled tasks, total[%d]pcs", resp.GetTotal())

	// restart tasks
	var count int32
	for _, t := range resp.GetItems() {
		if s.startTask(t) != nil {
			continue
		} else {
			count++
		}
	}

	s.log.Infof("Successfully started scheduled tasks, total[%d]pcs", count)

	return count, nil
}

// stopAllTask stop tasks within the current context (tenant) scope.
// Only iterate tasks returned by List (EvalQuery already filtered by the caller's tenant) and stop them one by one by type_name,
// avoid calling RemoveAllPeriodicTask() which would clear other tenants' tasks.
func (s *TaskService) stopAllTask(ctx context.Context) {
	// skip when taskScheduler is not injected, to avoid a nil dereference panic
	if s.taskScheduler == nil {
		s.log.Warnf("task scheduler is not available, skip stopAllTask")
		return
	}

	resp, err := s.List(ctx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
	})
	if err != nil {
		s.log.Errorf("Failed to get task list[%s]", err.Error())
		return
	}

	s.log.Infof("Stopping current tenant scheduled tasks, total[%d]pcs", resp.GetTotal())

	var count int32
	for _, t := range resp.GetItems() {
		if s.stopTask(t) != nil {
			continue
		} else {
			count++
		}
	}

	s.log.Infof("Successfully stopped scheduled tasks, total[%d]pcs", count)
}

// stopTask stop a task
func (s *TaskService) stopTask(t *taskV1.Task) error {
	if t == nil {
		return errors.New("task is nil")
	}

	// return unavailable when taskScheduler is not injected, to avoid a nil dereference panic
	if s.taskScheduler == nil {
		return taskV1.ErrorServiceUnavailable("task scheduler is not available")
	}

	if t.GetEnable() == false {
		return errors.New("task is not enable")
	}

	switch t.GetType() {
	case taskV1.Task_PERIODIC:
		return s.taskScheduler.RemovePeriodicTask(t.GetTypeName())

	case taskV1.Task_DELAY:

	case taskV1.Task_WAIT_RESULT:
	}

	return nil
}

// convertTaskOption convert task options
func (s *TaskService) convertTaskOption(t *taskV1.Task) (opts []asynq.Option, payload any) {
	if t == nil {
		return
	}

	if len(t.GetTaskPayload()) > 0 {
		_ = json.Unmarshal([]byte(t.GetTaskPayload()), &payload)
	}

	if t.TaskOptions != nil {
		if t.GetTaskOptions().GetMaxRetry() > 0 {
			opts = append(opts, asynq.MaxRetry(int(t.GetTaskOptions().GetMaxRetry())))
		}
		if t.GetTaskOptions().Timeout != nil {
			opts = append(opts, asynq.Timeout(t.GetTaskOptions().GetTimeout().AsDuration()))
		}
		if t.GetTaskOptions().Deadline != nil {
			opts = append(opts, asynq.Deadline(t.GetTaskOptions().GetDeadline().AsTime()))
		}
		if t.GetTaskOptions().ProcessIn != nil {
			opts = append(opts, asynq.ProcessIn(t.GetTaskOptions().GetProcessIn().AsDuration()))
		}
		if t.GetTaskOptions().ProcessAt != nil {
			opts = append(opts, asynq.ProcessAt(t.GetTaskOptions().GetProcessAt().AsTime()))
		}
		if t.GetTaskOptions().UniqueTtl != nil {
			opts = append(opts, asynq.Unique(t.GetTaskOptions().GetUniqueTtl().AsDuration()))
		}
		if t.GetTaskOptions().Retention != nil {
			opts = append(opts, asynq.Retention(t.GetTaskOptions().GetRetention().AsDuration()))
		}
		if t.GetTaskOptions().Group != nil {
			opts = append(opts, asynq.Group(t.GetTaskOptions().GetGroup()))
		}
		if t.GetTaskOptions().TaskId != nil {
			opts = append(opts, asynq.TaskID(t.GetTaskOptions().GetTaskId()))
		}
	}

	return
}

// startTask start a task
func (s *TaskService) startTask(t *taskV1.Task) error {
	if t == nil {
		return errors.New("task is nil")
	}

	// return unavailable when taskScheduler is not injected, to avoid a nil dereference panic
	if s.taskScheduler == nil {
		return taskV1.ErrorServiceUnavailable("task scheduler is not available")
	}

	if t.GetEnable() == false {
		return errors.New("task is not enable")
	}

	var opts []asynq.Option
	var payload any
	var err error

	switch t.GetType() {
	case taskV1.Task_PERIODIC:
		opts, payload = s.convertTaskOption(t)
		if _, err = s.taskScheduler.NewPeriodicTask(t.GetCronSpec(), t.GetTypeName(), payload, opts...); err != nil {
			s.log.Errorf("[%s] Failed to create scheduled task[%s]", t.GetTypeName(), err.Error())
			return err
		}

	case taskV1.Task_DELAY:
		opts, payload = s.convertTaskOption(t)
		if err = s.taskScheduler.NewTask(t.GetTypeName(), payload, opts...); err != nil {
			s.log.Errorf("[%s] Failed to create delayed task[%s]", t.GetTypeName(), err.Error())
			return err
		}

	case taskV1.Task_WAIT_RESULT:
		opts, payload = s.convertTaskOption(t)
		if err = s.taskScheduler.NewWaitResultTask(t.GetTypeName(), payload, opts...); err != nil {
			s.log.Errorf("[%s] Failed to create wait-result task[%s]", t.GetTypeName(), err.Error())
			return err
		}
	}

	return nil
}

// AsyncBackup asynchronous backup
func (s *TaskService) AsyncBackup(taskType string, taskData *task.BackupTaskData) error {
	s.log.Infof("AsyncBackup [%s] [%+v] [%s]", taskType, taskData, taskData.Name)
	return nil
}