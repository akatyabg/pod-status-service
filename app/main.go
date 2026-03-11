package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Version   string `json:"version"`
}

type InfoResponse struct {
	AppName     string `json:"app_name"`
	Environment string `json:"environment"`
	Hostname    string `json:"hostname"`
	Version     string `json:"version"`
}

type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Ready     bool   `json:"ready"`
	IP        string `json:"ip"`
	Node      string `json:"node"`
	StartTime string `json:"start_time,omitempty"`
}

type PodsResponse struct {
	Namespace string    `json:"namespace"`
	PodCount  int       `json:"pod_count"`
	Pods      []PodInfo `json:"pods"`
	Timestamp string    `json:"timestamp"`
}

var kubeClient *kubernetes.Clientset

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func initKubeClient() error {
	config, err := rest.InClusterConfig()
	if err != nil {
		return fmt.Errorf("failed to get in-cluster config: %w", err)
	}

	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	kubeClient = client
	log.Println("Kubernetes client initialized successfully")
	return nil
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   getEnv("APP_VERSION", "1.0.0"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()

	response := InfoResponse{
		AppName:     getEnv("APP_NAME", "interview-service"),
		Environment: getEnv("APP_ENV", "development"),
		Hostname:    hostname,
		Version:     getEnv("APP_VERSION", "1.0.0"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func podsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if kubeClient == nil {
		http.Error(w, `{"error":"Kubernetes client not initialized"}`, http.StatusServiceUnavailable)
		return
	}

	namespace := getEnv("POD_NAMESPACE", "interview")

	pods, err := kubeClient.CoreV1().Pods(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		log.Printf("Error listing pods: %v", err)
		http.Error(w, fmt.Sprintf(`{"error":"Failed to list pods: %s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	podInfos := make([]PodInfo, 0, len(pods.Items))
	for _, pod := range pods.Items {
		// Determine if pod is ready
		ready := false
		for _, cond := range pod.Status.Conditions {
			if cond.Type == "Ready" && cond.Status == "True" {
				ready = true
				break
			}
		}

		startTime := ""
		if pod.Status.StartTime != nil {
			startTime = pod.Status.StartTime.Format(time.RFC3339)
		}

		podInfos = append(podInfos, PodInfo{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Status:    string(pod.Status.Phase),
			Ready:     ready,
			IP:        pod.Status.PodIP,
			Node:      pod.Spec.NodeName,
			StartTime: startTime,
		})
	}

	response := PodsResponse{
		Namespace: namespace,
		PodCount:  len(podInfos),
		Pods:      podInfos,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(response)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the Interview Service!\n")
}

func main() {
	port := getEnv("APP_PORT", "8080")
	appName := getEnv("APP_NAME", "interview-service")
	appEnv := getEnv("APP_ENV", "development")
	appVersion := getEnv("APP_VERSION", "1.0.0")
	logLevel := getEnv("LOG_LEVEL", "debug")
	hostname, _ := os.Hostname()

	log.Println("========================================")
	log.Printf("  Application: %s", appName)
	log.Printf("  Version:     %s", appVersion)
	log.Printf("  Environment: %s", appEnv)
	log.Printf("  Log Level:   %s", logLevel)
	log.Printf("  Hostname:    %s", hostname)
	log.Printf("  Port:        %s", port)
	log.Println("========================================")

	// Initialize Kubernetes client
	if err := initKubeClient(); err != nil {
		log.Printf("Warning: %v - /pods endpoint will not work", err)
	}

	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/info", infoHandler)
	http.HandleFunc("/pods", podsHandler)

	log.Printf("Starting server on port %s...", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
