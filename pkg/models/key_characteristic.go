package models

type KeyCharacteristic string

const (
	KeyCharacteristicEpisodeBased     KeyCharacteristic = "EPISODE_BASED"
	KeyCharacteristicPartC            KeyCharacteristic = "PART_C"
	KeyCharacteristicPartD            KeyCharacteristic = "PART_D"
	KeyCharacteristicPayment          KeyCharacteristic = "PAYMENT"
	KeyCharacteristicPopulationBased  KeyCharacteristic = "POPULATION_BASED"
	KeyCharacteristicPreventative     KeyCharacteristic = "PREVENTATIVE"
	KeyCharacteristicServiceDelivery  KeyCharacteristic = "SERVICE_DELIVERY"
	KeyCharacteristicSharedSavings    KeyCharacteristic = "SHARED_SAVINGS"
	KeyCharacteristicOther            KeyCharacteristic = "OTHER"
	KeyCharacteristicMedicaidModel    KeyCharacteristic = "MEDICAID_MODEL"
	KeyCharacteristicMedicareFfsModel KeyCharacteristic = "MEDICARE_FFS_MODEL"
)

func (k KeyCharacteristic) String() string {
	return string(k)
}
