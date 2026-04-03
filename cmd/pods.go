package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var podsCmd = &cobra.Command{
	Use:   "pods",
	Short: "Pod 목록 조회",
	Run: func(cmd *cobra.Command, args []string) {
		pods, err := clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			fmt.Printf("Pod 조회 실패: %v\n", err)
			return
		}

		fmt.Printf("%-50s %-10s %-10s\n", "NAME", "STATUS", "RESTARTS")
		fmt.Println("----------------------------------------------------------------------")
		for _, pod := range pods.Items {
			restarts := int32(0)
			if len(pod.Status.ContainerStatuses) > 0 {
				restarts = pod.Status.ContainerStatuses[0].RestartCount
			}
			fmt.Printf("%-50s %-10s %-10d\n", pod.Name, pod.Status.Phase, restarts)
		}
	},
}
