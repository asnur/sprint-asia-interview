package subtasks

import "todo-list-be/pkg/resource"

type (
	Repository interface {
		IGetSubTasks
		IGetListSubTasks
		ICreateSubtask
		IUpdateSubtask
		IDeleteSubtask
	}

	repository struct {
		resource resource.Resource
	}
)

func Newrepository(
	resource resource.Resource,
) Repository {
	return &repository{
		resource: resource,
	}
}
