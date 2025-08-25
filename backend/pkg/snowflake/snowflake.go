package snowflake

import (
	"fmt"
	"sync"
	"time"
)

// Snowflake ID生成器
// 64位ID结构：1位符号位 + 41位时间戳 + 10位机器ID + 12位序列号

const (
	// 时间戳位数
	timestampBits = 41
	// 机器ID位数
	machineIDBits = 10
	// 序列号位数
	sequenceBits = 12

	// 最大机器ID
	maxMachineID = -1 ^ (-1 << machineIDBits)
	// 最大序列号
	maxSequence = -1 ^ (-1 << sequenceBits)

	// 时间戳左移位数
	timestampShift = sequenceBits + machineIDBits
	// 机器ID左移位数
	machineIDShift = sequenceBits

	// 基准时间戳 (2024-01-01 00:00:00 UTC)
	epoch = 1704067200000
)

// Generator 雪花ID生成器
type Generator struct {
	mutex     sync.Mutex
	machineID int64
	sequence  int64
	lastTime  int64
}

// NewGenerator 创建新的雪花ID生成器
func NewGenerator(machineID int64) (*Generator, error) {
	if machineID < 0 || machineID > maxMachineID {
		return nil, fmt.Errorf("machine ID must be between 0 and %d", maxMachineID)
	}

	return &Generator{
		machineID: machineID,
		sequence:  0,
		lastTime:  0,
	}, nil
}

// Generate 生成雪花ID
func (g *Generator) Generate() int64 {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	now := time.Now().UnixMilli()

	if now < g.lastTime {
		// 时钟回拨，等待到上次时间
		time.Sleep(time.Duration(g.lastTime-now) * time.Millisecond)
		now = time.Now().UnixMilli()
	}

	if now == g.lastTime {
		// 同一毫秒内，序列号递增
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			// 序列号溢出，等待下一毫秒
			for now <= g.lastTime {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		// 新的毫秒，序列号重置
		g.sequence = 0
	}

	g.lastTime = now

	// 组装ID
	id := ((now - epoch) << timestampShift) |
		(g.machineID << machineIDShift) |
		g.sequence

	return id
}

// ParseID 解析雪花ID
func ParseID(id int64) (timestamp int64, machineID int64, sequence int64) {
	timestamp = (id >> timestampShift) + epoch
	machineID = (id >> machineIDShift) & maxMachineID
	sequence = id & maxSequence
	return
}

// GetTimestamp 从雪花ID中提取时间戳
func GetTimestamp(id int64) time.Time {
	timestamp, _, _ := ParseID(id)
	return time.UnixMilli(timestamp)
}

// GetMachineID 从雪花ID中提取机器ID
func GetMachineID(id int64) int64 {
	_, machineID, _ := ParseID(id)
	return machineID
}

// GetSequence 从雪花ID中提取序列号
func GetSequence(id int64) int64 {
	_, _, sequence := ParseID(id)
	return sequence
}

// 全局生成器实例
var (
	defaultGenerator *Generator
	once             sync.Once
)

// InitDefault 初始化默认生成器
func InitDefault(machineID int64) error {
	var err error
	once.Do(func() {
		defaultGenerator, err = NewGenerator(machineID)
	})
	return err
}

// GenerateID 使用默认生成器生成ID
func GenerateID() int64 {
	if defaultGenerator == nil {
		//TODO这里之后改在配置文件
		InitDefault(1)
	}
	return defaultGenerator.Generate()
}

// GenerateIDString 生成字符串格式的ID
func GenerateIDString() string {
	return fmt.Sprintf("%d", GenerateID())
}

// IsValidID 检查是否为有效的雪花ID
func IsValidID(id int64) bool {
	if id <= 0 {
		return false
	}

	timestamp, machineID, sequence := ParseID(id)

	// 检查时间戳是否合理（不能早于基准时间，不能晚于当前时间太多）
	now := time.Now().UnixMilli()
	if timestamp < epoch || timestamp > now+1000 {
		return false
	}

	// 检查机器ID范围
	if machineID < 0 || machineID > maxMachineID {
		return false
	}

	// 检查序列号范围
	if sequence < 0 || sequence > maxSequence {
		return false
	}

	return true
}

// Benchmark 性能测试函数
func Benchmark(count int) time.Duration {
	generator, _ := NewGenerator(1)

	start := time.Now()
	for i := 0; i < count; i++ {
		generator.Generate()
	}
	return time.Since(start)
}

// GetInfo 获取雪花ID的详细信息
func GetInfo(id int64) map[string]interface{} {
	timestamp, machineID, sequence := ParseID(id)

	return map[string]interface{}{
		"id":         id,
		"timestamp":  timestamp,
		"time":       time.UnixMilli(timestamp).Format("2006-01-02 15:04:05.000"),
		"machine_id": machineID,
		"sequence":   sequence,
		"valid":      IsValidID(id),
	}
}
