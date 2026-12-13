package cpu

import "time"

type Attributes struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CPUSpec struct {
	ModelID                  int64      `json:"model_id"`
	Manufacturer             Attributes `json:"manufacturer"`
	ModelName                string     `json:"model_name"`
	Description              string     `json:"description"`
	Architecture             Attributes `json:"architecture"`
	Series                   Attributes `json:"series"`
	Socket                   Attributes `json:"socket"`
	CoreCount                int32      `json:"core_count"`
	ThreadCount              int32      `json:"thread_count"`
	BaseClockMHz             float64    `json:"base_clock_mhz"`
	MaxBoostClockMHz         float64    `json:"max_boost_clock_mhz"`
	L1CacheKB                float64    `json:"l1_cache_kb"`
	L2CacheMB                float64    `json:"l2_cache_mb"`
	L3CacheMB                float64    `json:"l3_cache_mb"`
	TDPW                     float64    `json:"tdp_w"`
	HasIntegratedGraphics    bool       `json:"has_integrated_graphics"`
	IntergratedGPU           Attributes `json:"intergrated_gpu"`
	MaxMemoryCapacityGB      float64    `json:"max_memory_capacity_gb"`
	MemoryChannelCount       int32      `json:"memory_channel_count"`
	PCIE                     Attributes `json:"pcie"`
	UnlockedMultiplier       bool       `json:"unlocked_multiplier"`
	CoolerIncluded           bool       `json:"cooler_included"`
	MaxOperatingTemperatureC float64    `json:"max_operating_temperature_c"`
	SupportedMemoryTypes     []string   `json:"supported_memory_types"`
	SupportedInstructionSets []string   `json:"supported_instruction_sets"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

type CreateCPUSpec struct {
	ManufacturerID             int64     `json:"manufacturer_id"`
	ModelName                  string    `json:"model_name"`
	Description                string    `json:"description"`
	ArchitectureID             int64     `json:"architecture_id"`
	SeriesID                   int64     `json:"series_id"`
	SocketID                   int64     `json:"socket_id"`
	CoreCount                  int32     `json:"core_count"`
	ThreadCount                int32     `json:"thread_count"`
	BaseClockMHz               float64   `json:"base_clock_mhz"`
	MaxBoostClockMHz           float64   `json:"max_boost_clock_mhz"`
	L1CacheKB                  float64   `json:"l1_cache_kb"`
	L2CacheMB                  float64   `json:"l2_cache_mb"`
	L3CacheMB                  float64   `json:"l3_cache_mb"`
	TDPW                       float64   `json:"tdp_w"`
	HasIntegratedGraphics      bool      `json:"has_integrated_graphics"`
	IntergratedGPUID           int64     `json:"intergrated_gpu_id"`
	MaxMemoryCapacityGB        float64   `json:"max_memory_capacity_gb"`
	MemoryChannelCount         int32     `json:"memory_channel_count"`
	PCIEID                     int64     `json:"pcie_id"`
	UnlockedMultiplier         bool      `json:"unlocked_multiplier"`
	CoolerIncluded             bool      `json:"cooler_included"`
	MaxOperatingTemperatureC   float64   `json:"max_operating_temperature_c"`
	SupportedMemoryTypeIDs     []int64   `json:"supported_memory_type_ids"`
	SupportedInstructionSetIDs []int64   `json:"supported_instruction_set_ids"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
}
