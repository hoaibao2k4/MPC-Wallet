package mpc

import (
	"context"

	cinterop "github.com/coinbase/cb-mpc-go/internal/cgo"
)

// HDKeysetEdDSA2PDKG runs 2-party HD keyset DKG for EdDSA. Returns an opaque keyset blob.
func HDKeysetEdDSA2PDKG(ctx context.Context, job Job2P, curve Curve) ([]byte, error) {
	cgoJob, err := toCGOJob2P(job)
	if err != nil {
		return nil, wrapPublicError("HDKeysetEdDSA2PDKG", err)
	}
	cgoCurve, err := toCGOCurve(curve)
	if err != nil {
		return nil, wrapPublicError("HDKeysetEdDSA2PDKG", err)
	}
	blob, err := cinterop.HDKeysetEdDSA2PDKG(ctx, cgoJob, cgoCurve)
	return wrapResult1("HDKeysetEdDSA2PDKG", blob, err)
}

// HDKeysetEdDSA2PRefresh refreshes an EdDSA HD keyset share.
func HDKeysetEdDSA2PRefresh(ctx context.Context, job Job2P, keysetBlob []byte) ([]byte, error) {
	cgoJob, err := toCGOJob2P(job)
	if err != nil {
		return nil, wrapPublicError("HDKeysetEdDSA2PRefresh", err)
	}
	blob, err := cinterop.HDKeysetEdDSA2PRefresh(ctx, cgoJob, keysetBlob)
	return wrapResult1("HDKeysetEdDSA2PRefresh", blob, err)
}

// HDKeysetEdDSA2PDeriveEdDSA2PKeys derives multiple EdDSA-2P key blobs from an HD keyset.
func HDKeysetEdDSA2PDeriveEdDSA2PKeys(ctx context.Context, job Job2P, keysetBlob []byte,
	hardened []uint32, nonHardened [][]uint32, sidIn []byte) (sidOut []byte, eddsaKeyBlobs [][]byte, err error) {
	cgoJob, err := toCGOJob2P(job)
	if err != nil {
		return nil, nil, wrapPublicError("HDKeysetEdDSA2PDeriveEdDSA2PKeys", err)
	}
	sidOut, eddsaKeyBlobs, err = cinterop.HDKeysetEdDSA2PDeriveEdDSA2PKeys(ctx, cgoJob, keysetBlob, hardened, nonHardened, sidIn)
	return wrapResult2("HDKeysetEdDSA2PDeriveEdDSA2PKeys", sidOut, eddsaKeyBlobs, err)
}

// HDKeysetEdDSA2PExtractRootPublicKeyCompressed extracts the root compressed public key from an EdDSA keyset blob.
func HDKeysetEdDSA2PExtractRootPublicKeyCompressed(keysetBlob []byte) ([]byte, error) {
	pub, err := cinterop.HDKeysetEdDSA2PExtractRootPublicKeyCompressed(keysetBlob)
	return wrapResult1("HDKeysetEdDSA2PExtractRootPublicKeyCompressed", pub, err)
}
