package cmd

import (
	"context"
	"fmt"

	"github.com/Jantonio14/cloudstore-cli/internal/aws"
	"github.com/Jantonio14/cloudstore-cli/internal/services"
	"github.com/spf13/cobra"
)

var uploadBucket string
var uploadFile string

var uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload a file to S3",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		client, err := aws.NewS3Client(ctx)
		if err != nil {
			return err
		}

		service := services.NewS3Service(client)

		if err := service.UploadFile(ctx, uploadBucket, uploadFile); err != nil {
			return err
		}

		fmt.Printf("Uploaded %s to bucket %s\n", uploadFile, uploadBucket)
		return nil
	},
}

func init() {
	uploadCmd.Flags().StringVar(&uploadBucket, "bucket", "", "S3 bucket name")
	uploadCmd.Flags().StringVar(&uploadFile, "file", "", "Path to file to upload")
	uploadCmd.MarkFlagRequired("bucket")
	uploadCmd.MarkFlagRequired("file")

	rootCmd.AddCommand(uploadCmd)
}
