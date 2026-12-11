// Cross-checks tests/vectors/x25519.txt (made by Go) with x25519-dalek.
// "error" lines (all-zero result) must come out as 32 zero bytes here.
// Usage: cargo run --release -- ../../vectors/x25519.txt
fn arr(s: &str) -> [u8; 32] {
    let v = hex::decode(s).unwrap();
    let mut a = [0u8; 32];
    a.copy_from_slice(&v);
    a
}

fn main() {
    let path = std::env::args().nth(1).expect("vector file");
    let text = std::fs::read_to_string(path).unwrap();
    let mut n = 0;
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        match f[0] {
            "x25519" => {
                let got = x25519_dalek::x25519(arr(f[1]), arr(f[2]));
                if f[3] == "error" {
                    assert_eq!(got, [0u8; 32], "{}", line);
                } else {
                    assert_eq!(hex::encode(got), f[3], "{}", line);
                }
            }
            "ecdh" => {
                let got = x25519_dalek::x25519(arr(f[1]), x25519_dalek::x25519(arr(f[2]), x25519_dalek::X25519_BASEPOINT_BYTES));
                assert_eq!(hex::encode(got), f[4]);
                let pubk = x25519_dalek::x25519(arr(f[1]), x25519_dalek::X25519_BASEPOINT_BYTES);
                assert_eq!(hex::encode(pubk), f[3]);
            }
            "base" => {
                let got = x25519_dalek::x25519(arr(f[1]), x25519_dalek::X25519_BASEPOINT_BYTES);
                assert_eq!(hex::encode(got), f[2]);
            }
            _ => panic!("kind"),
        }
        n += 1;
    }
    println!("rust x25519-dalek agrees on {} vectors", n);
}
