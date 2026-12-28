//! The same idempotency key as the Go package `idempotency`, computed in Rust.
//!
//! A key has to mean the same thing in every service that computes it. If an
//! agent runtime in Go and a ledger in Rust disagree by one byte, a retry
//! looks like a new payment. So both implementations check one shared vector.
//!
//! SHA-256 is written out here (FIPS 180-4) so the crate has no dependencies;
//! a production service would use a reviewed crate such as `sha2`.

/// The business meaning of one write. Tool, account, entry and invoice say
/// which payment it is and go into the key. Amount and currency are checked
/// against what the ledger stored for the key, not hashed. Amounts are
/// integers in minor units.
#[derive(Clone, Copy)]
pub struct Intent<'a> {
    pub tool: &'a str,
    pub account: &'a str,
    pub entry_ref: &'a str,
    pub invoice_id: &'a str,
    pub amount_minor: i64,
    pub currency: &'a str,
}

#[derive(Debug, PartialEq)]
pub enum Invalid {
    MissingField,
    NonPositiveAmount(i64),
    BadCurrency,
}

impl Intent<'_> {
    pub fn validate(&self) -> Result<(), Invalid> {
        if self.tool.is_empty() || self.account.is_empty() || self.entry_ref.is_empty() || self.invoice_id.is_empty() {
            return Err(Invalid::MissingField);
        }
        if self.amount_minor <= 0 {
            return Err(Invalid::NonPositiveAmount(self.amount_minor));
        }
        let c = self.currency.as_bytes();
        if c.len() != 3 || !c.iter().all(u8::is_ascii_uppercase) {
            return Err(Invalid::BadCurrency);
        }
        Ok(())
    }

    /// "idk1_" and the first 16 bytes, in hex, of SHA-256 over "idk1" and
    /// each identity field as a 4-byte big-endian length followed by its bytes.
    pub fn key(&self) -> String {
        let mut msg = b"idk1".to_vec();
        for f in [self.tool, self.account, self.entry_ref, self.invoice_id] {
            msg.extend_from_slice(&(f.len() as u32).to_be_bytes());
            msg.extend_from_slice(f.as_bytes());
        }
        let digest = sha256(&msg);
        let hex: String = digest[..16].iter().map(|b| format!("{b:02x}")).collect();
        format!("idk1_{hex}")
    }
}

const K: [u32; 64] = [
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
];

pub fn sha256(data: &[u8]) -> [u8; 32] {
    let mut h: [u32; 8] = [
        0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
    ];
    let mut m = data.to_vec();
    m.push(0x80);
    while m.len() % 64 != 56 {
        m.push(0);
    }
    m.extend_from_slice(&((data.len() as u64) * 8).to_be_bytes());
    for block in m.chunks(64) {
        let mut w = [0u32; 64];
        for i in 0..16 {
            w[i] = u32::from_be_bytes(block[4 * i..4 * i + 4].try_into().unwrap());
        }
        for i in 16..64 {
            let s0 = w[i - 15].rotate_right(7) ^ w[i - 15].rotate_right(18) ^ (w[i - 15] >> 3);
            let s1 = w[i - 2].rotate_right(17) ^ w[i - 2].rotate_right(19) ^ (w[i - 2] >> 10);
            w[i] = w[i - 16].wrapping_add(s0).wrapping_add(w[i - 7]).wrapping_add(s1);
        }
        let [mut a, mut b, mut c, mut d, mut e, mut f, mut g, mut hh] = h;
        for i in 0..64 {
            let s1 = e.rotate_right(6) ^ e.rotate_right(11) ^ e.rotate_right(25);
            let ch = (e & f) ^ (!e & g);
            let t1 = hh.wrapping_add(s1).wrapping_add(ch).wrapping_add(K[i]).wrapping_add(w[i]);
            let s0 = a.rotate_right(2) ^ a.rotate_right(13) ^ a.rotate_right(22);
            let maj = (a & b) ^ (a & c) ^ (b & c);
            let t2 = s0.wrapping_add(maj);
            hh = g;
            g = f;
            f = e;
            e = d.wrapping_add(t1);
            d = c;
            c = b;
            b = a;
            a = t1.wrapping_add(t2);
        }
        for (x, y) in h.iter_mut().zip([a, b, c, d, e, f, g, hh]) {
            *x = x.wrapping_add(y);
        }
    }
    let mut out = [0u8; 32];
    for (i, x) in h.iter().enumerate() {
        out[4 * i..4 * i + 4].copy_from_slice(&x.to_be_bytes());
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    fn hex(b: &[u8]) -> String {
        b.iter().map(|x| format!("{x:02x}")).collect()
    }

    #[test]
    fn sha256_known_answers() {
        // FIPS 180-4 examples.
        assert_eq!(hex(&sha256(b"abc")), "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad");
        assert_eq!(hex(&sha256(b"")), "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855");
    }

    #[test]
    fn same_key_as_go() {
        let i = Intent { tool: "apply_payment", account: "DE89370400440532013000", entry_ref: "2026121200042", invoice_id: "INV-104", amount_minor: 125000, currency: "EUR" };
        assert_eq!(i.key(), "idk1_ae7c78ac895d5e3db19af0b3efbb1ea4");
        assert_eq!(Intent { amount_minor: 1250, ..i }.key(), i.key(), "amount is not part of the key");
    }

    #[test]
    fn rejects_what_go_rejects() {
        let ok = Intent { tool: "apply_payment", account: "DE89370400440532013000", entry_ref: "E1", invoice_id: "INV-7", amount_minor: 5000, currency: "EUR" };
        assert_eq!(ok.validate(), Ok(()));
        assert_eq!(Intent { amount_minor: 0, ..ok }.validate(), Err(Invalid::NonPositiveAmount(0)));
        assert_eq!(Intent { entry_ref: "", ..ok }.validate(), Err(Invalid::MissingField));
        assert_eq!(Intent { account: "", ..ok }.validate(), Err(Invalid::MissingField));
        assert_eq!(Intent { amount_minor: -5000, ..ok }.validate(), Err(Invalid::NonPositiveAmount(-5000)));
        assert_eq!(Intent { currency: "eur", ..ok }.validate(), Err(Invalid::BadCurrency));
    }
}
