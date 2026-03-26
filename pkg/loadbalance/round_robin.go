package loadbalance

import (
	"sync"
	"sync/atomic"
)

// BackendNode 后端节点信息
type BackendNode struct {
	Address string
	Healthy bool // 健康状态
	Weight  int  // 权重（用于加权轮询）
}

// RoundRobin 轮询算法：轮询负载均衡器
type RoundRobin struct {
	index uint32        //原子计数器，保证并发安全
	nodes []BackendNode // 节点列表
	mu    sync.RWMutex  // 保护 nodes 的读写锁
}

// NewRoundRobin 创建轮询负载均衡器
func NewRoundRobin() *RoundRobin {
	return &RoundRobin{
		index: 0,
		nodes: make([]BackendNode, 0),
	}
}

// UpdateNodes 更新节点列表（支持动态添加/删除节点）
func (rr *RoundRobin) UpdateNodes(addresses []string) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	// 保留原有节点的权重信息
	oldNodes := make(map[string]BackendNode)
	for _, node := range rr.nodes {
		oldNodes[node.Address] = node
	}

	// 构建新节点列表
	newNodes := make([]BackendNode, 0, len(addresses))
	for _, addr := range addresses {
		node := BackendNode{
			Address: addr,
			Healthy: true,
			Weight:  1,
		}
		// 保留原有节点的状态
		if oldNode, exists := oldNodes[addr]; exists {
			node.Weight = oldNode.Weight
		}
		newNodes = append(newNodes, node)
	}

	rr.nodes = newNodes
}

// MarkNodeUnhealthy 标记节点为不健康
func (rr *RoundRobin) MarkNodeUnhealthy(address string) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	for i, node := range rr.nodes {
		if node.Address == address {
			rr.nodes[i].Healthy = false
			break
		}
	}
}

// MarkNodeHealthy 标记节点为健康
func (rr *RoundRobin) MarkNodeHealthy(address string) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	for i, node := range rr.nodes {
		if node.Address == address {
			rr.nodes[i].Healthy = true
			break
		}
	}
}

func (rr *RoundRobin) Select(nodes []string) string {
	//rr.mu.RLock()
	//defer rr.mu.RUnlock()

	if len(nodes) == 0 {
		return ""
	}

	// 关键修复：先确保 nodes 已同步到 rr.nodes
	rr.mu.Lock()
	if len(rr.nodes) == 0 || len(rr.nodes) != len(nodes) {
		// 初始化或重新同步节点列表
		rr.nodes = make([]BackendNode, 0, len(nodes))
		for _, addr := range nodes {
			rr.nodes = append(rr.nodes, BackendNode{
				Address: addr,
				Healthy: true, // 初始化时默认为健康节点
				Weight:  1,
			})
		}
	}
	rr.mu.Unlock()

	// 读取节点列表进行轮询
	rr.mu.RLock()
	currentNodes := rr.nodes
	rr.mu.RUnlock()

	// 尝试找到健康的节点
	maxAttempts := len(currentNodes)
	println("maxAttempts:", maxAttempts)
	for attempt := 0; attempt < maxAttempts; attempt++ {
		// 原子计数器自增，取模实现轮询
		idx := atomic.AddUint32(&rr.index, 1) % uint32(len(currentNodes))
		target := currentNodes[idx]

		// 检查节点健康状态
		if target.Healthy {
			return target.Address
		}
	}

	// 如果没有健康节点，返回第一个节点（降级处理）
	// 降级处理：如果没有健康节点，返回第一个节点
	// 这样可以让请求继续尝试访问，有可能节点已经恢复
	if len(currentNodes) > 0 {
		return currentNodes[0].Address
	}
	return ""
}
