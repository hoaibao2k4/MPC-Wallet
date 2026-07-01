#include <climits>
#include <cstdlib>
#include <cstring>
#include <new>
#include <vector>

#include <cbmpc/api/curve.h>
#include <cbmpc/api/hd_keyset_ecdsa_2p.h>
#include <cbmpc/c_api/hd_keyset_ecdsa_2p.h>
#include <cbmpc/core/buf.h>
#include <cbmpc/core/error.h>
#include <cbmpc/core/job.h>

#include "util.h"

namespace {

using namespace coinbase::capi::detail;

// Convert cmem (little-endian uint32 array) to api bip32_path_t
inline coinbase::api::hd_keyset_ecdsa_2p::bip32_path_t path_from_cmem(cmem_t m) {
  coinbase::api::hd_keyset_ecdsa_2p::bip32_path_t p;
  if (m.size <= 0 || !m.data || (m.size % 4 != 0)) return p;
  const uint8_t* data = static_cast<const uint8_t*>(m.data);
  size_t n = m.size / 4;
  p.indices.reserve(n);
  for (size_t i = 0; i < n; ++i) {
    uint32_t v = static_cast<uint32_t>(data[i * 4]) |
                 (static_cast<uint32_t>(data[i * 4 + 1]) << 8) |
                 (static_cast<uint32_t>(data[i * 4 + 2]) << 16) |
                 (static_cast<uint32_t>(data[i * 4 + 3]) << 24);
    p.indices.push_back(v);
  }
  return p;
}

} // namespace

extern "C" {

cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_dkg(const cbmpc_2pc_job_t* job, cbmpc_curve_id_t curve, cmem_t* out_keyset_blob) {
  try {
    if (!out_keyset_blob) return E_BADARG;
    *out_keyset_blob = cmem_t{nullptr, 0};

    const auto vjob = validate_2pc_job(job);
    if (vjob) return vjob;

    coinbase::api::party_2p_t self_cpp;
    auto pconv = to_cpp_party(job->self, self_cpp);
    if (pconv) return pconv;

    coinbase::api::curve_id curve_cpp;
    auto cconv = to_cpp_curve(curve, curve_cpp);
    if (cconv) return cconv;

    job_2p_cpp_ctx_t ctx(job, self_cpp);
    coinbase::buf_t keyset_blob;
    const coinbase::error_t rv = coinbase::api::hd_keyset_ecdsa_2p::dkg(ctx.job, curve_cpp, keyset_blob);
    if (rv) return rv;

    return alloc_cmem_from_buf(keyset_blob, out_keyset_blob);
  } catch (const std::bad_alloc&) {
    if (out_keyset_blob) *out_keyset_blob = cmem_t{nullptr, 0};
    return E_INSUFFICIENT;
  } catch (...) {
    if (out_keyset_blob) *out_keyset_blob = cmem_t{nullptr, 0};
    return E_GENERAL;
  }
}

cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_refresh(const cbmpc_2pc_job_t* job, cmem_t keyset_blob, cmem_t* out_new_keyset_blob) {
  try {
    if (!out_new_keyset_blob) return E_BADARG;
    *out_new_keyset_blob = cmem_t{nullptr, 0};

    const auto vjob = validate_2pc_job(job);
    if (vjob) return vjob;
    const auto vkb = validate_cmem(keyset_blob);
    if (vkb) return vkb;

    coinbase::api::party_2p_t self_cpp;
    auto pconv = to_cpp_party(job->self, self_cpp);
    if (pconv) return pconv;

    job_2p_cpp_ctx_t ctx(job, self_cpp);
    coinbase::buf_t new_blob;
    const coinbase::error_t rv = coinbase::api::hd_keyset_ecdsa_2p::refresh(ctx.job, view_cmem(keyset_blob), new_blob);
    if (rv) return rv;

    return alloc_cmem_from_buf(new_blob, out_new_keyset_blob);
  } catch (const std::bad_alloc&) {
    if (out_new_keyset_blob) *out_new_keyset_blob = cmem_t{nullptr, 0};
    return E_INSUFFICIENT;
  } catch (...) {
    if (out_new_keyset_blob) *out_new_keyset_blob = cmem_t{nullptr, 0};
    return E_GENERAL;
  }
}

cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_derive_ecdsa_2p_keys(const cbmpc_2pc_job_t* job,
                                                           cmem_t keyset_blob,
                                                           cmem_t hardened_path,
                                                           cmems_t non_hardened_paths,
                                                           cmem_t sid_in,
                                                           cmem_t* sid_out,
                                                           cmems_t* out_ecdsa_key_blobs) {
  try {
    if (!out_ecdsa_key_blobs) return E_BADARG;
    if (sid_out) *sid_out = cmem_t{nullptr, 0};
    *out_ecdsa_key_blobs = cmems_t{0, nullptr, nullptr};

    const auto vjob = validate_2pc_job(job);
    if (vjob) return vjob;
    const auto vkb = validate_cmem(keyset_blob);
    if (vkb) return vkb;

    coinbase::api::party_2p_t self_cpp;
    auto pconv = to_cpp_party(job->self, self_cpp);
    if (pconv) return pconv;

    job_2p_cpp_ctx_t ctx(job, self_cpp);

    auto hard = path_from_cmem(hardened_path);

    std::vector<coinbase::api::hd_keyset_ecdsa_2p::bip32_path_t> nonhards;
    if (non_hardened_paths.count > 0 && non_hardened_paths.sizes && non_hardened_paths.data) {
      int offset = 0;
      for (int i = 0; i < non_hardened_paths.count; ++i) {
        int sz = non_hardened_paths.sizes[i];
        cmem_t one = {nullptr, 0};
        if (sz > 0) {
          one.data = static_cast<uint8_t*>(non_hardened_paths.data) + offset;
          one.size = sz;
          offset += sz;
        }
        nonhards.push_back(path_from_cmem(one));
      }
    }

    coinbase::buf_t sid(sid_in.data, sid_in.size);
    std::vector<coinbase::buf_t> derived;
    const coinbase::error_t rv = coinbase::api::hd_keyset_ecdsa_2p::derive_ecdsa_2p_keys(
        ctx.job, view_cmem(keyset_blob), hard, nonhards, sid, derived);
    if (rv) return rv;

    if (sid_out) {
      auto rs = alloc_cmem_from_buf(sid, sid_out);
      if (rs) return rs;
    }
    return alloc_cmems_from_bufs(derived, out_ecdsa_key_blobs);
  } catch (const std::bad_alloc&) {
    if (sid_out) *sid_out = cmem_t{nullptr, 0};
    if (out_ecdsa_key_blobs) *out_ecdsa_key_blobs = cmems_t{0, nullptr, nullptr};
    return E_INSUFFICIENT;
  } catch (...) {
    if (sid_out) *sid_out = cmem_t{nullptr, 0};
    if (out_ecdsa_key_blobs) *out_ecdsa_key_blobs = cmems_t{0, nullptr, nullptr};
    return E_GENERAL;
  }
}

cbmpc_error_t cbmpc_hd_keyset_ecdsa_2p_extract_root_public_key_compressed(cmem_t keyset_blob, cmem_t* out_Q_compressed) {
  try {
    if (!out_Q_compressed) return E_BADARG;
    *out_Q_compressed = cmem_t{nullptr, 0};
    const auto vkb = validate_cmem(keyset_blob);
    if (vkb) return vkb;

    coinbase::buf_t Q;
    const coinbase::error_t rv = coinbase::api::hd_keyset_ecdsa_2p::extract_root_public_key_compressed(view_cmem(keyset_blob), Q);
    if (rv) return rv;

    return alloc_cmem_from_buf(Q, out_Q_compressed);
  } catch (const std::bad_alloc&) {
    if (out_Q_compressed) *out_Q_compressed = cmem_t{nullptr, 0};
    return E_INSUFFICIENT;
  } catch (...) {
    if (out_Q_compressed) *out_Q_compressed = cmem_t{nullptr, 0};
    return E_GENERAL;
  }
}

} // extern "C"
