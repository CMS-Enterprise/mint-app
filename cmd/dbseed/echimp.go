package main

import (
	_ "embed"

	"github.com/google/uuid"

	"github.com/cms-enterprise/mint-app/pkg/echimptestdata"
)

// ffsCRTDLModelPlanID is the seeded Medicare FFS plan that has extra CRs and TDLs
var ffsCRTDLModelPlanID = uuid.MustParse("6f1c2a9e-3b7d-4e58-9a41-2d8c5f0b7e13")

// SeedEChimpBucket uploads EChimp data to MINIO if it has not yet happened
func (s *Seeder) SeedEChimpBucket() {
	err := echimptestdata.SeedEChimpTestDataWithExtra(s.Config.EChimpClient, s.Config.viperConfig, ffsCRTDLModelPlanID, 3)
	if err != nil {
		panic(err)
	}

}
