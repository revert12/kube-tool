package cmd

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
)

var tailLines int64

var logsCmd = &cobra.Command{
	Use:   "logs <pod-name>",
	Short: "Pod 로그 조회",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		podName := args[0]

		req := clientset.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{
			TailLines: &tailLines,
		})

		stream, err := req.Stream(context.TODO())
		if err != nil {
			fmt.Printf("로그 조회 실패: %v\n", err)
			return
		}
		defer stream.Close()

		logs, err := io.ReadAll(stream)
		if err != nil {
			fmt.Printf("로그 읽기 실패: %v\n", err)
			return
		}

		fmt.Print(string(logs))
	},
}

func init() {
	logsCmd.Flags().Int64VarP(&tailLines, "tail", "t", 100, "출력할 로그 라인 수")
}
