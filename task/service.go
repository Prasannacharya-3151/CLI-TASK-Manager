package task

type TaskService struct {
	tasks []Task
	nextID int
}

func NewTaskService(initialTasks []Task) *TaskService {
	nextID := 1

	// find highest existing ID
	for _, t := range initialTasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}

	return &TaskService{
		tasks:  initialTasks,
		nextID: nextID,
	}
}

//creating a new task and adding it to the list of tasks in TaskService struct
func (s *TaskService) AddTask(title string) Task {
	task := Task{
		ID: s.nextID,
		Title: title,
		Completed: false,
	}
	s.tasks = append(s.tasks, task)
	s.nextID++
	return task
}



func (s *TaskService) GetTasks() []Task {
	return s.tasks
}

func (s *TaskService) CompleteTask(id int) bool {
	for i, task := range s.tasks {
		if task.ID == id {
			s.tasks[i].Completed = true
			return true
		}
	}
	return false
}

func (s *TaskService) DeleteTask(id int) bool {
	for i, task := range s.tasks{
		if task.ID == id{
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return true
		}
	}
	return false
}


