package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

var restartCmd = &cobra.Command{
	Use:   "restart <deployment-name>",
	Short: "Deployment 재시작 (rollout restart)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		deployName := args[0]

		// rollout restart = annotation 업데이트로 구현
		patch := fmt.Sprintf(`{"spec":{"template":{"metadata":{"annotations":{"kubectl.kubernetes.io/restartedAt":"%s"}}}}}`,
			time.Now().Format(time.RFC3339))

		_, err := clientset.AppsV1().Deployments(namespace).Patch(
			context.TODO(),
			deployName,
			types.MergePatchType,
			[]byte(patch),
			metav1.PatchOptions{},
		)
		if err != nil {
			fmt.Printf("재시작 실패: %v\n", err)
			return
		}

		fmt.Printf("deployment/%s 재시작 완료\n", deployName)
	},
}
