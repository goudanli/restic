package ui

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

// BackupReporter 负责定期向服务器报告备份数据量
type BackupReporter struct {
	ctx              context.Context
	cancel           context.CancelFunc
	serverURL        string
	interval         time.Duration
	httpClient       *http.Client
	recordID         string
	businessType     string
	heartBeatTimeout int64
	startTime        time.Time // 传输开始时间
}

// BackupReport 表示要发送到服务器的数据结构
type BackupReport struct {
	Timestamp        time.Time `json:"timestamp"`
	BytesTransferred int64     `json:"bytes_transferred"`
	TotalFiles       int64     `json:"total_files"`
	Speed            float64   `json:"speed"`
	Errors           int64     `json:"errors"`
	RecordID         string    `json:"record_id"`
	BusinessType     string    `json:"business_type"`
}

// NewBackupReporter 创建一个新的备份报告器
func NewBackupReporter(serverURL, BackupRecordID, BackupBusinessType string) *BackupReporter {
	ctx, cancel := context.WithCancel(context.Background())
	// 创建自定义Transport
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 关闭证书验证
		},
	}
	return &BackupReporter{
		ctx:              ctx,
		cancel:           cancel,
		serverURL:        serverURL,
		interval:         3 * time.Second,
		httpClient:       &http.Client{Timeout: 20 * time.Second, Transport: tr},
		recordID:         BackupRecordID,
		businessType:     BackupBusinessType,
		heartBeatTimeout: 60,
		startTime:        time.Now(),
	}
}

// sendReport 发送单个报告到服务器
func (br *BackupReporter) SendReport(total, processed, transferred uint64) error {
	req, err := http.NewRequest("POST", br.serverURL+"/updateStatistics", nil)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	elapsed := time.Since(br.startTime).Seconds()
	if elapsed <= 0 {
		elapsed = 1
	}
	speedBps := float64(processed) / elapsed
	values := req.URL.Query()
	values.Add("recordId", br.recordID)
	values.Add("businessType", br.businessType)
	values.Add("total", strconv.FormatUint(total, 10))
	values.Add("backuped", strconv.FormatUint(processed, 10))
	values.Add("transferred", strconv.FormatUint(transferred, 10))
	values.Add("speed", strconv.FormatInt(int64(speedBps), 10))
	req.URL.RawQuery = values.Encode()
	fmt.Println(req.URL.String())
	req.Header.Set("Content-Type", "application/json")

	// resp, err := br.httpClient.Do(req)
	// if err != nil {
	// 	return fmt.Errorf("error sending request: %w", err)
	// }
	// defer resp.Body.Close()

	// if resp.StatusCode != http.StatusOK {
	// 	return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	// }

	return nil
}

func (br *BackupReporter) SendHeartBeat() error {
	req, err := http.NewRequest("POST", br.serverURL+"/updateHeartBeatTimer", nil)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}
	values := req.URL.Query()
	values.Add("recordId", br.recordID)
	values.Add("businessType", br.businessType)
	values.Add("processId", strconv.Itoa(os.Getpid()))
	req.URL.RawQuery = values.Encode()
	fmt.Println(req.URL.String())

	req.Header.Set("Content-Type", "application/json")

	// resp, err := br.httpClient.Do(req)
	// if err != nil {
	// 	return fmt.Errorf("error sending request: %v", err)
	// }
	// defer resp.Body.Close()

	// if resp.StatusCode != http.StatusOK {
	// 	return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	// }
	return nil
}
