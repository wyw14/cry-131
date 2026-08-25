package defrost

func (c *Coordinator) Cancel(taskID, sessionID string) (Task, error) {
	task, err := c.Complete(taskID, sessionID)
	if err != nil {
		return Task{}, err
	}
	task.Status = "cancelled"
	c.state.Put(task)
	return task, nil
}

func (c *Coordinator) List() []Task {
	return c.state.List()
}

func (c *Coordinator) Utilization() map[string]float64 {
	total, used := c.broker.Utilization()
	return map[string]float64{"total_kw": total, "used_kw": used, "available_kw": total - used}
}
