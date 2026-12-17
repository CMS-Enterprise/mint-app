package echimptestdata

import (
	"bytes"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/parquet-go/parquet-go"
	"github.com/spf13/viper"

	"github.com/cms-enterprise/mint-app/pkg/appconfig"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/s3"
)

// SeedEChimpTestDataWithExtra uploads the embedded ECHIMP data plus `count` additional CRs and TDLs
// associated with the given model plan. The embedded parquet files are not modified.
func SeedEChimpTestDataWithExtra(eChimpClient *s3.S3Client, viperConfig *viper.Viper, modelPlanID uuid.UUID, count int) error {
	err := uploadWithExtraRows(eChimpClient, viperConfig.GetString(appconfig.AWSS3ECHIMPCRFileName), fsCrDataParquet, count,
		func(row models.EChimpCRRaw, i int) models.EChimpCRRaw {
			row.CrNumber = fmt.Sprintf("FFS900%d", i)
			row.AssociatedModelUids = modelPlanID.String()
			return row
		})
	if err != nil {
		return err
	}

	return uploadWithExtraRows(eChimpClient, viperConfig.GetString(appconfig.AWSS3ECHIMPTDLFileName), tdlDataParquet, count,
		func(row models.EChimpTDLRaw, i int) models.EChimpTDLRaw {
			row.TdlNumber = fmt.Sprintf("TDL900%d", i)
			row.AssociatedModelUids = modelPlanID.String()
			return row
		})
}

// uploadWithExtraRows appends copies of the first row, altered by makeRow, and uploads the result
func uploadWithExtraRows[T any](
	eChimpClient *s3.S3Client,
	key string,
	data []byte,
	count int,
	makeRow func(row T, i int) T,
) error {
	rows, err := parquet.Read[T](bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("no ECHIMP test rows found for %s", key)
	}

	template := rows[0]
	for i := 1; i <= count; i++ {
		rows = append(rows, makeRow(template, i))
	}

	buf := &bytes.Buffer{}
	if err := parquet.Write(buf, rows); err != nil {
		return err
	}

	return eChimpClient.UploadFile(context.TODO(), bytes.NewReader(buf.Bytes()), key)
}
