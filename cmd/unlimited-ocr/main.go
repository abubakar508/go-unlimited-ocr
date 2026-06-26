package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/abubakar508/go-unlimited-ocr/internal/client"
	"github.com/abubakar508/go-unlimited-ocr/internal/pdf"
	"github.com/abubakar508/go-unlimited-ocr/internal/server"
	"github.com/spf13/cobra"
)

func main() {
	var imageDir, pdfFile, outputDir, gpu, modelDir, imageMode, serverLog string
	var concurrency int

	rootCmd := &cobra.Command{
		Use:   "unlimited-ocr",
		Short: "Unlimited-OCR client",
		Run: func(cmd *cobra.Command, args []string) {
			if imageDir == "" && pdfFile == "" {
				fmt.Println("Error: Either --image-dir or --pdf must be provided.")
				os.Exit(1)
			}

			if err := os.MkdirAll(outputDir, 0755); err != nil {
				fmt.Println("Failed to create output directory:", err)
				os.Exit(1)
			}

			if err := os.MkdirAll(filepath.Dir(serverLog), 0755); err != nil {
				fmt.Println("Failed to create log directory:", err)
				os.Exit(1)
			}

			os.Setenv("CUDA_VISIBLE_DEVICES", gpu)

			srvManager := server.NewManager()
			fmt.Println("Starting SGLang server...")
			if err := srvManager.Start(modelDir, client.Host, client.Port, serverLog); err != nil {
				fmt.Println("Failed to start server:", err)
				os.Exit(1)
			}
			defer srvManager.Stop()

			fmt.Println("Waiting for server to be healthy...")
			if err := srvManager.WaitForHealth(client.ServerURL, time.Duration(client.ServerTimeout)*time.Second); err != nil {
				fmt.Println("Server health check failed:", err)
				os.Exit(1)
			}

			var images []string
			if pdfFile != "" {
				fmt.Println("Converting PDF to images...")
				var err error
				images, err = pdf.ConvertToImages(pdfFile, outputDir, client.PDFDPI)
				if err != nil {
					fmt.Println("Failed to convert PDF:", err)
					os.Exit(1)
				}
			} else {
				entries, err := os.ReadDir(imageDir)
				if err != nil {
					fmt.Println("Failed to read image directory:", err)
					os.Exit(1)
				}
				for _, entry := range entries {
					if !entry.IsDir() {
						images = append(images, filepath.Join(imageDir, entry.Name()))
					}
				}
			}

			type Job struct {
				Input  string
				Output string
			}
			jobs := make(chan Job, len(images))

			for _, img := range images {
				base := filepath.Base(img)
				name := strings.TrimSuffix(base, filepath.Ext(base))
				outPath := filepath.Join(outputDir, name+".md")
				jobs <- Job{Input: img, Output: outPath}
			}
			close(jobs)

			var wg sync.WaitGroup
			sglClient := client.NewSGLangClient()
			start := time.Now()

			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for job := range jobs {
						res, err := sglClient.InferOne(job.Input, imageMode)
						if err != nil {
							fmt.Printf("Error processing %s: %v\n", job.Input, err)
							continue
						}
						err = os.WriteFile(job.Output, []byte(res), 0644)
						if err != nil {
							fmt.Printf("Error writing output for %s: %v\n", job.Input, err)
						} else {
							fmt.Printf("Processed %s -> %s\n", job.Input, job.Output)
						}
					}
				}()
			}

			wg.Wait()
			duration := time.Since(start)
			fmt.Printf("Total time: %v\n", duration)
		},
	}

	rootCmd.Flags().StringVar(&imageDir, "image-dir", "", "Directory of images")
	rootCmd.Flags().StringVar(&pdfFile, "pdf", "", "PDF file path")
	rootCmd.Flags().StringVar(&outputDir, "output-dir", "./outputs", "Output directory")
	rootCmd.Flags().IntVar(&concurrency, "concurrency", 8, "Concurrent workers")
	rootCmd.Flags().StringVar(&gpu, "gpu", "0", "GPU ID")
	rootCmd.Flags().StringVar(&modelDir, "model-dir", "baidu/Unlimited-OCR", "Model directory")
	rootCmd.Flags().StringVar(&imageMode, "image-mode", "gundam", "Image mode 'gundam' or 'base'")
	rootCmd.Flags().StringVar(&serverLog, "server-log", "./log/sglang_server.log", "Server log path")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
