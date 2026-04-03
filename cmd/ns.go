package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var nsCmd = &cobra.Command{
	Use:   "ns",
	Short: "네임스페이스 목록 조회",
	Run: func(cmd *cobra.Command, args []string) {
		nsList, err := clientset.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			fmt.Printf("네임스페이스 조회 실패: %v\n", err)
			return
		}

		fmt.Println("NAMESPACE")
		fmt.Println("---------")
		for _, ns := range nsList.Items {
			fmt.Println(ns.Name)
		}
	},
}
