package service

import (
	"github.com/kubev2v/migration-planner/pkg/inventory"
)

func MergeInventories(inventories []inventory.Inventory) inventory.Inventory {
	result := inventory.Inventory{
		VCenterID:      "aggregated_vcenter_id",
		VCenterVersion: "aggregated_version",
		Clusters:       make(map[string]inventory.InventoryData),
	}

	for _, inv := range inventories {
		for name, data := range inv.Clusters {
			key := inv.VCenterID + "/" + name
			result.Clusters[key] = data
		}

		if inv.VCenter != nil {
			if result.VCenter == nil {
				cp := *inv.VCenter
				result.VCenter = &cp
			} else {
				merged := mergeInventoryData(*result.VCenter, *inv.VCenter)
				result.VCenter = &merged
			}
		}
	}

	return result
}

func mergeInventoryData(a, b inventory.InventoryData) inventory.InventoryData {
	return inventory.InventoryData{
		Infra: mergeInfra(a.Infra, b.Infra),
		VMs:   mergeVMs(a.VMs, b.VMs),
	}
}

func mergeInfra(a, b inventory.InfraData) inventory.InfraData {
	return inventory.InfraData{
		Hosts:                 append(a.Hosts, b.Hosts...),
		HostPowerStates:       mergeIntMap(a.HostPowerStates, b.HostPowerStates),
		Datastores:            append(a.Datastores, b.Datastores...),
		Networks:              append(a.Networks, b.Networks...),
		TotalHosts:            a.TotalHosts + b.TotalHosts,
		TotalDatacenters:      a.TotalDatacenters + b.TotalDatacenters,
		ClustersPerDatacenter: append(a.ClustersPerDatacenter, b.ClustersPerDatacenter...),
	}
}

func mergeVMs(a, b inventory.VMsData) inventory.VMsData {
	return inventory.VMsData{
		Total:                       a.Total + b.Total,
		TotalMigratable:             a.TotalMigratable + b.TotalMigratable,
		TotalMigratableWithWarnings: a.TotalMigratableWithWarnings + b.TotalMigratableWithWarnings,
		TotalWithSharedDisks:        a.TotalWithSharedDisks + b.TotalWithSharedDisks,
		PowerStates:                 mergeIntMap(a.PowerStates, b.PowerStates),
		OSInfo:                      mergeOSInfoMap(a.OSInfo, b.OSInfo),
		CPUCores:                    mergeBreakdown(a.CPUCores, b.CPUCores),
		RamGB:                       mergeBreakdown(a.RamGB, b.RamGB),
		DiskCount:                   mergeBreakdown(a.DiskCount, b.DiskCount),
		DiskGB:                      mergeBreakdown(a.DiskGB, b.DiskGB),
		NicCount:                    mergeBreakdown(a.NicCount, b.NicCount),
		DistributionByCPUTier:       mergeIntMap(a.DistributionByCPUTier, b.DistributionByCPUTier),
		DistributionByMemoryTier:    mergeIntMap(a.DistributionByMemoryTier, b.DistributionByMemoryTier),
		DistributionByNICCount:      mergeIntMap(a.DistributionByNICCount, b.DistributionByNICCount),
		DistributionByComplexity:    mergeIntMap(a.DistributionByComplexity, b.DistributionByComplexity),
		ComplexityDistribution:      mergeDiskSizeTierMap(a.ComplexityDistribution, b.ComplexityDistribution),
		DiskSizeTiers:               mergeDiskSizeTierMap(a.DiskSizeTiers, b.DiskSizeTiers),
		DiskComplexityTiers:         mergeDiskSizeTierMap(a.DiskComplexityTiers, b.DiskComplexityTiers),
		DiskTypes:                   mergeDiskTypeMap(a.DiskTypes, b.DiskTypes),
		MigrationWarnings:           mergeMigrationIssues(a.MigrationWarnings, b.MigrationWarnings),
		NotMigratableReasons:        mergeMigrationIssues(a.NotMigratableReasons, b.NotMigratableReasons),
	}
}

func mergeBreakdown(a, b inventory.ResourceBreakdown) inventory.ResourceBreakdown {
	return inventory.ResourceBreakdown{
		Total:                          a.Total + b.Total,
		TotalForMigratable:             a.TotalForMigratable + b.TotalForMigratable,
		TotalForMigratableWithWarnings: a.TotalForMigratableWithWarnings + b.TotalForMigratableWithWarnings,
		TotalForNotMigratable:          a.TotalForNotMigratable + b.TotalForNotMigratable,
	}
}

func mergeIntMap(a, b map[string]int) map[string]int {
	if a == nil && b == nil {
		return nil
	}
	result := make(map[string]int)
	for k, v := range a {
		result[k] += v
	}
	for k, v := range b {
		result[k] += v
	}
	return result
}

func mergeDiskSizeTierMap(a, b map[string]inventory.DiskSizeTierSummary) map[string]inventory.DiskSizeTierSummary {
	if a == nil && b == nil {
		return nil
	}
	result := make(map[string]inventory.DiskSizeTierSummary)
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		existing := result[k]
		existing.VMCount += v.VMCount
		existing.TotalSizeTB += v.TotalSizeTB
		result[k] = existing
	}
	return result
}

func mergeDiskTypeMap(a, b map[string]inventory.DiskTypeSummary) map[string]inventory.DiskTypeSummary {
	if a == nil && b == nil {
		return nil
	}
	result := make(map[string]inventory.DiskTypeSummary)
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		existing := result[k]
		existing.VMCount += v.VMCount
		existing.TotalSizeTB += v.TotalSizeTB
		result[k] = existing
	}
	return result
}

func mergeOSInfoMap(a, b map[string]inventory.OSInfo) map[string]inventory.OSInfo {
	if a == nil && b == nil {
		return nil
	}
	result := make(map[string]inventory.OSInfo)
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		existing := result[k]
		existing.Count += v.Count
		if v.IsSupported {
			existing.IsSupported = true
		}
		if existing.UpgradeRecommendation == "" {
			existing.UpgradeRecommendation = v.UpgradeRecommendation
		}
		result[k] = existing
	}
	return result
}

func mergeMigrationIssues(a, b []inventory.MigrationIssue) []inventory.MigrationIssue {
	if a == nil && b == nil {
		return nil
	}
	index := make(map[string]int)
	var result []inventory.MigrationIssue
	for _, issue := range a {
		key := issue.Label + "|" + issue.Assessment
		index[key] = len(result)
		result = append(result, issue)
	}
	for _, issue := range b {
		key := issue.Label + "|" + issue.Assessment
		if idx, ok := index[key]; ok {
			result[idx].Count += issue.Count
		} else {
			index[key] = len(result)
			result = append(result, issue)
		}
	}
	return result
}
