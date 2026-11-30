package colorfulstage

import (
	"bytes"
	"context"
	"testing"
)

// clientIntegrityReportBody is an encrypted integrity-report body captured from the real game client on a clean
// device.
const clientIntegrityReportBody = "361fb4c265551e0b2ff201561248f23762e1139a68d9a3ebc132c83eed207465" +
	"c5c748c98442617f259be8d4deace5239bf3e82222db1c052c7c388705451b1a" +
	"e4c2975affcfbd45beec4dfd299c48975277081bcdb7516e5c289d504fce71eb" +
	"a6645b395ea05b89f8dd0eb15fdc5da192d456878714ad9b54960dfa9a86824e" +
	"7bb9c549c54090f0ac5fdfe88c5bdf075fd76171e3ccf31813bb0ecc845e4f77" +
	"794b700f1e5382b108cef42d67e6db20a79a3c6206d7fd0e1e9cb36b39a18ace" +
	"ca4c822e581cef9287db2517eefec330f1735af146e680ac9a3a941643fa976f" +
	"ff2b87f3270942ce4d8ed3cd56cf360aae63d2da0e0affeb9ce449ac36032a2a" +
	"3b247fa0c5d07f94866a3b0fa5c97427cdab87369809fd57ecafaa591a2f0f13" +
	"4371ea3074097bf7e22bbdd16c02d887cdbb131c3666f25d4bae7f80dc751582" +
	"4ea3ccb906811fc22eedd3055fe68472"

func TestReportDeviceIntegritySendsClientBody(t *testing.T) {
	c, got := serveSignedIn(t, nil, "POST /user/{id}/{route}")

	if err := c.ReportDeviceIntegrity(context.Background()); err != nil {
		t.Fatalf("ReportDeviceIntegrity: %v", err)
	}
	if want := mustDecodeHex(t, clientIntegrityReportBody); !bytes.Equal(got.body, want) {
		t.Errorf("body = %x, want the captured client body %x", got.body, want)
	}
}
