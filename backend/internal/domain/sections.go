package domain

// SectionKey — раздел интерфейса, доступный сотруднику.
type SectionKey string

const (
	SectionOrders             SectionKey = "orders"
	SectionTasks              SectionKey = "tasks"
	SectionTaskTypes          SectionKey = "task_types"
	SectionCatalog            SectionKey = "catalog"
	SectionEquipment          SectionKey = "equipment"
	SectionEquipmentExemplars SectionKey = "equipment_exemplars"
	SectionWarehouse          SectionKey = "warehouse"
	SectionEquipmentTypes     SectionKey = "equipment_types"
	SectionDictionaries       SectionKey = "dictionaries"
	SectionProducts           SectionKey = "products"
	SectionTeam               SectionKey = "team"
	SectionUsers              SectionKey = "users"
)

var roleSections = map[Role][]SectionKey{
	RoleManager: {
		SectionOrders,
		SectionTasks,
		SectionTaskTypes,
		SectionEquipment,
		SectionEquipmentExemplars,
		SectionEquipmentTypes,
		SectionDictionaries,
		SectionProducts,
	},
	RoleEngineer: {
		SectionOrders,
		SectionTasks,
		SectionEquipment,
		SectionEquipmentExemplars,
	},
	RoleAdmin: {
		SectionOrders,
		SectionTasks,
		SectionTaskTypes,
		SectionCatalog,
		SectionEquipment,
		SectionEquipmentExemplars,
		SectionWarehouse,
		SectionEquipmentTypes,
		SectionDictionaries,
		SectionProducts,
		SectionTeam,
		SectionUsers,
	},
}

// DefaultSectionsForRole возвращает разделы, открытые сотруднику по умолчанию.
func DefaultSectionsForRole(role Role) []string {
	keys := roleSections[role]
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		result = append(result, string(key))
	}
	return result
}

// NormalizeSections оставляет только доступные роли разделы. Задачи открыты
// всегда; пустой запрос означает только обязательный раздел.
func NormalizeSections(role Role, requested []string) []string {
	keys := roleSections[role]
	if len(keys) == 0 {
		return []string{}
	}
	requestedSet := make(map[string]struct{}, len(requested))
	for _, key := range requested {
		requestedSet[key] = struct{}{}
	}
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		if key == SectionTasks {
			result = append(result, string(key))
			continue
		}
		if _, ok := requestedSet[string(key)]; ok {
			result = append(result, string(key))
		}
	}
	return result
}
