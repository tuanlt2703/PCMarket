CREATE VIEW cpu_spec_detail AS
SELECT cpu.model_id,
       -- Manufacturer name
       mf.id AS manufacturer_id, mf.name AS manufacturer_name,
       -- CPU Model name + description
       md.model_name, md.description,
       -- CPU Architecture
       arc.id AS architecture_id, arc.name AS architecture_name,
       -- CPU Series
       ser.id AS series_id, ser.name AS series_name,
       -- CPU Sockets
       skt.id AS socket_id, skt.name AS socket_name,
       cpu.core_count, cpu.thread_count,
       cpu.base_clock_mhz, cpu.max_boost_clock_mhz,
       cpu.l1_cache_kb, cpu.l2_cache_mb, cpu.l3_cache_mb, cpu.tdp_w,
       cpu.has_integrated_graphics,
       -- CPU intergrated GPU
       gpu.id AS gpu_id, gpu.name AS gpu_name,
       cpu.max_memory_capacity_gb, cpu.memory_channel_count,
       -- CPU pcie generations supported
       pcie.id AS pcie_id, pcie.name AS pcie_name,
       cpu.unlocked_multiplier, cpu.cooler_included, cpu.max_operating_temperature_c,
       ARRAY(SELECT mem.name 
               FROM cpu_supported_memory_types memsup
               JOIN memory_types mem ON memsup.memory_type_id = mem.id
              WHERE memsup.cpu_model_id = cpu.model_id) AS supported_memory_types,
       ARRAY(SELECT ins.name 
               FROM cpu_supported_instruction_sets inssup
               JOIN cpu_instruction_sets ins ON inssup.instruction_set_id = ins.id
              WHERE inssup.cpu_model_id = cpu.model_id) AS supported_instruction_sets,
       cpu.created_at,
       cpu.updated_at
  FROM cpu_specs cpu
  JOIN models md ON cpu.model_id = md.id
  JOIN manufacturers mf ON md.manufacturer_id = mf.id
  JOIN cpu_architectures arc ON cpu.architecture_id = arc.id
  JOIN cpu_series ser ON cpu.cpu_series_id = ser.id
  JOIN cpu_sockets skt ON cpu.socket_id = skt.id
  JOIN gpu_chipsets gpu ON cpu.integrated_gpu_chipset_id = gpu.id
  JOIN pcie_generations pcie ON cpu.pcie_generation_id = pcie.id;
