package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"gitub.com/OFFICIALNITIN/go-todo-cli/internal/storage"
	"gitub.com/OFFICIALNITIN/go-todo-cli/internal/todo"
)

var service *todo.Service

func initService() {
	store := &storage.JSONStore{
		FilePath: "data/todos.json",
	}

	service = todo.NewService(store)
}

func RegisterCommands(rootCmd *cobra.Command) {

	initService()

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(doneCmd)
	rootCmd.AddCommand(deleteCmd)
}

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new todo task",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {

		title := args[0]

		err := service.AddTask(title)
		if err != nil {
			return err
		}

		fmt.Println("Task added successfully")
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",

	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := service.ListTasks()
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found")
			return nil
		}

		for _, t := range tasks {
			status := " "
			if t.Completed {
				status = "✓"
			}

			fmt.Printf("[%s] %d %s\n", status, t.ID, t.Title)
		}

		return nil
	},
}

var doneCmd = &cobra.Command{
	Use:   "done [id]",
	Short: "Mark a task as completed",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task id")
		}

		err = service.CompleteTask(id)
		if err != nil {
			return err
		}

		fmt.Println("Task marked as completed")
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a task",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task id")
		}

		err = service.DeleteTask(id)
		if err != nil {
			return err
		}

		fmt.Println("Task deleted successfully")
		return nil
	},
}
