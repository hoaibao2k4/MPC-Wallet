#pragma once

#include <cbmpc/c_api/common.h>
#include <cbmpc/c_api/job.h>

#ifdef __cplusplus
extern "C" {
#endif

// HD keyset DKG for ECDSA-2PC.
//
// Ownership:
// - On success, out_keyset_blob->data is allocated by the library and must be freed with cbmpc_cmem_free.
// - On failure, *out_keyset_blob = {NULL, 0}.
// Supported curves: P256, SECP256K1 (not Ed25519).
cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_dkg(const cbmpc_2pc_job_t* job, cbmpc_curve_id_t curve, cmem_t* out_keyset_blob);

// HD keyset refresh.
//
// Ownership same as DKG.
cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_refresh(const cbmpc_2pc_job_t* job, cmem_t keyset_blob, cmem_t* out_new_keyset_blob);

// Derive ECDSA-2P key blobs from an HD keyset.
//
// Path representation (simple portable convention):
// - hardened_path: cmem_t containing raw little-endian uint32 indices (size must be multiple of 4).
// - non_hardened_paths: cmems_t where each entry is one path (same encoding as hardened_path).
// - sid_in / sid_out: same semantics as ecdsa_2p sign (can be empty on input).
//
// Output:
// - out_ecdsa_key_blobs will contain exactly as many blobs as non_hardened_paths entries.
// - Each blob is a standard ECDSA-2P key blob usable with cbmpc_ecdsa_2p_* functions.
//
// Ownership:
// - On success, sid_out (if provided) and out_ecdsa_key_blobs are allocated and must be freed with cbmpc_cmem_free / cbmpc_cmems_free.
// - On failure outputs are zeroed.
cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_derive_ecdsa_2p_keys(const cbmpc_2pc_job_t* job,
                                                           cmem_t keyset_blob,
                                                           cmem_t hardened_path,
                                                           cmems_t non_hardened_paths,
                                                           cmem_t sid_in,
                                                           cmem_t* sid_out,
                                                           cmems_t* out_ecdsa_key_blobs);

// Extract the compressed root public key Q from a keyset blob.
cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_extract_root_public_key_compressed(cmem_t keyset_blob, cmem_t* out_Q_compressed);

#ifdef __cplusplus
}
#endif
