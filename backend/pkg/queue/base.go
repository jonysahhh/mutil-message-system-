package queue

type QueueType string

const (
	QueueTypeUrgent     QueueType = "urgent"      // 紧急队列
	QueueTypeHigh       QueueType = "high"        // 高优先级队列
	QueueTypeMedium     QueueType = "medium"      // 中优先级队列
	QueueTypeLow        QueueType = "low"         // 低优先级队列
	QueueTypeNormal     QueueType = "normal"      // 默认队列
	QueueTypeProcessing QueueType = "processing"  // 处理中队列
	QueueTypeScheduled  QueueType = "scheduled"   // 定时队列
	QueueTypeRetry      QueueType = "retry"       // 重试队列
	QueueTypeDeadLetter QueueType = "dead_letter" // 死信队列
)

var DefaultQueues = []QueueType{
	QueueTypeUrgent,
	QueueTypeHigh,
	QueueTypeMedium,
	QueueTypeLow,
	QueueTypeNormal,
	QueueTypeProcessing,
	QueueTypeScheduled,
	QueueTypeRetry,
	QueueTypeDeadLetter,
}
