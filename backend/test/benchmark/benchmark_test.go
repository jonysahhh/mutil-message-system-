package benchmark

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"multi-message-system/internal/model"
	"multi-message-system/internal/testutil"
	"multi-message-system/pkg/snowflake"
	"multi-message-system/pkg/utils"
)

// BenchmarkMessageProcessing 消息处理性能测试
func BenchmarkMessageProcessing(b *testing.B) {
	// 设置测试数据库
	testDB := testutil.NewTestDB(&testing.T{})
	defer testDB.Close()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// 创建测试消息
			message := &model.Message{
				ID:          snowflake.GenerateIDString(),
				Title:       "Benchmark Message",
				Content:     "This is a benchmark test message",
				ContentType: model.ContentTypeText,
				Recipient:   "benchmark@example.com",
				Source:      "benchmark",
				Priority:    model.PriorityMedium,
				Status:      model.MessageStatusPending,
			}

			// 模拟消息处理
			err := testDB.DB.Create(message).Error
			if err != nil {
				b.Fatalf("Failed to create message: %v", err)
			}

			// 模拟消息状态更新
			message.Status = model.MessageStatusSuccess
			err = testDB.DB.Save(message).Error
			if err != nil {
				b.Fatalf("Failed to update message: %v", err)
			}
		}
	})
}

// BenchmarkConcurrentMessageSending 并发消息发送性能测试
func BenchmarkConcurrentMessageSending(b *testing.B) {
	const numWorkers = 10
	const messagesPerWorker = 100

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		start := time.Now()

		for w := 0; w < numWorkers; w++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()

				for m := 0; m < messagesPerWorker; m++ {
					// 模拟消息发送
					message := &model.Message{
						ID:        snowflake.GenerateIDString(),
						Content:   "Concurrent test message",
						Recipient: fmt.Sprintf("test%d@example.com", m),
						Source:    "benchmark",
						Priority:  model.PriorityMedium,
					}

					// 模拟处理延迟
					time.Sleep(time.Microsecond * 100)

					// 模拟成功处理
					_ = message
				}
			}(w)
		}

		wg.Wait()
		duration := time.Since(start)

		totalMessages := numWorkers * messagesPerWorker
		throughput := float64(totalMessages) / duration.Seconds()

		b.ReportMetric(throughput, "messages/sec")
		b.ReportMetric(duration.Seconds(), "total_time")
	}
}

// BenchmarkPasswordHashing 密码哈希性能测试
func BenchmarkPasswordHashing(b *testing.B) {
	password := "testpassword123"

	b.Run("HashPassword", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := utils.HashPassword(password)
			if err != nil {
				b.Fatalf("Failed to hash password: %v", err)
			}
		}
	})

	// 先生成一个哈希用于验证测试
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		b.Fatalf("Failed to generate hash for benchmark: %v", err)
	}

	b.Run("CheckPassword", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if !utils.CheckPassword(password, hashedPassword) {
				b.Fatalf("Password check failed")
			}
		}
	})
}

// BenchmarkStringOperations 字符串操作性能测试
func BenchmarkStringOperations(b *testing.B) {
	testString := "This is a test string for benchmark testing"

	b.Run("CamelToSnake", func(b *testing.B) {
		camelCase := "thisIsACamelCaseString"
		for i := 0; i < b.N; i++ {
			_ = utils.CamelToSnake(camelCase)
		}
	})

	b.Run("SnakeToCamel", func(b *testing.B) {
		snakeCase := "this_is_a_snake_case_string"
		for i := 0; i < b.N; i++ {
			_ = utils.SnakeToCamel(snakeCase)
		}
	})

	b.Run("IsEmail", func(b *testing.B) {
		email := "test@example.com"
		for i := 0; i < b.N; i++ {
			_ = utils.IsEmail(email)
		}
	})

	b.Run("MaskEmail", func(b *testing.B) {
		email := "testuser@example.com"
		for i := 0; i < b.N; i++ {
			_ = utils.MaskEmail(email)
		}
	})

	b.Run("TruncateString", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = utils.TruncateString(testString, 20)
		}
	})
}

// BenchmarkTimeOperations 时间操作性能测试
func BenchmarkTimeOperations(b *testing.B) {
	now := time.Now()

	b.Run("FormatTime", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = utils.FormatTime(now, utils.DateTimeFormat)
		}
	})

	b.Run("ParseTime", func(b *testing.B) {
		timeStr := "2023-01-01 12:00:00"
		for i := 0; i < b.N; i++ {
			_, err := utils.ParseTime(utils.DateTimeFormat, timeStr)
			if err != nil {
				b.Fatalf("Failed to parse time: %v", err)
			}
		}
	})

	b.Run("IsToday", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = utils.IsToday(now)
		}
	})

	b.Run("StartOfDay", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = utils.StartOfDay(now)
		}
	})

	b.Run("DiffDays", func(b *testing.B) {
		yesterday := now.AddDate(0, 0, -1)
		for i := 0; i < b.N; i++ {
			_ = utils.DiffDays(yesterday, now)
		}
	})
}

// BenchmarkCryptoOperations 加密操作性能测试
func BenchmarkCryptoOperations(b *testing.B) {
	plaintext := "This is a test message for encryption"
	key := "12345678901234567890123456789012" // 32字节密钥

	b.Run("MD5Hash", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = utils.MD5Hash(plaintext)
		}
	})

	b.Run("SHA256Hash", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = utils.SHA256Hash(plaintext)
		}
	})

	b.Run("AESEncrypt", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := utils.AESEncrypt(plaintext, key)
			if err != nil {
				b.Fatalf("Failed to encrypt: %v", err)
			}
		}
	})

	// 先加密一次用于解密测试
	encrypted, err := utils.AESEncrypt(plaintext, key)
	if err != nil {
		b.Fatalf("Failed to encrypt for benchmark: %v", err)
	}

	b.Run("AESDecrypt", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := utils.AESDecrypt(encrypted, key)
			if err != nil {
				b.Fatalf("Failed to decrypt: %v", err)
			}
		}
	})

	b.Run("GenerateRandomString", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := utils.GenerateRandomString(32)
			if err != nil {
				b.Fatalf("Failed to generate random string: %v", err)
			}
		}
	})
}

// BenchmarkDatabaseOperations 数据库操作性能测试
func BenchmarkDatabaseOperations(b *testing.B) {
	testDB := testutil.NewTestDB(&testing.T{})
	defer testDB.Close()

	b.Run("CreateMessage", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			message := &model.Message{
				ID:        snowflake.GenerateIDString(),
				Content:   "Benchmark message",
				Recipient: "test@example.com",
				Source:    "benchmark",
				Priority:  model.PriorityMedium,
				Status:    model.MessageStatusPending,
			}

			err := testDB.DB.Create(message).Error
			if err != nil {
				b.Fatalf("Failed to create message: %v", err)
			}
		}
	})

	// 先创建一些消息用于查询测试
	for i := 0; i < 100; i++ {
		message := &model.Message{
			ID:        snowflake.GenerateIDString(),
			Content:   "Query benchmark message",
			Recipient: "query@example.com",
			Source:    "benchmark",
			Priority:  model.PriorityMedium,
			Status:    model.MessageStatusPending,
		}
		testDB.DB.Create(message)
	}

	b.Run("QueryMessages", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var messages []model.Message
			err := testDB.DB.Where("source = ?", "benchmark").Limit(10).Find(&messages).Error
			if err != nil {
				b.Fatalf("Failed to query messages: %v", err)
			}
		}
	})

	b.Run("UpdateMessage", func(b *testing.B) {
		// 先创建一个消息
		message := &model.Message{
			ID:        snowflake.GenerateIDString(),
			Content:   "Update benchmark message",
			Recipient: "update@example.com",
			Source:    "benchmark",
			Priority:  model.PriorityMedium,
			Status:    model.MessageStatusPending,
		}
		testDB.DB.Create(message)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := testDB.DB.Model(message).Update("status", model.MessageStatusSuccess).Error
			if err != nil {
				b.Fatalf("Failed to update message: %v", err)
			}
		}
	})
}

// BenchmarkMemoryUsage 内存使用测试
func BenchmarkMemoryUsage(b *testing.B) {
	b.Run("MessageCreation", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			message := &model.Message{
				ID:        snowflake.GenerateIDString(),
				Content:   "Memory test message",
				Recipient: "memory@example.com",
				Source:    "memory-test",
				Priority:  model.PriorityMedium,
				Status:    model.MessageStatusPending,
				Metadata:  make(map[string]interface{}),
			}
			_ = message
		}
	})

	b.Run("SliceOperations", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			slice := make([]string, 0, 100)
			for j := 0; j < 100; j++ {
				slice = append(slice, fmt.Sprintf("item-%d", j))
			}
		}
	})
}
