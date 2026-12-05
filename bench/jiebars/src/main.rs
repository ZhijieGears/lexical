//! Native measurement of jieba-rs 0.11.0 for the Chinese part-of-speech part (launchpad docs/platform/gears.md
//! section 2.3, step one), in the line format of devkit gearbench's bench/native.yaml: one `value <ns/value>
//! <cpu-ns/value> <B/value>` line per sample, `mem <bytes>` when GEARBENCH_MEM=1, and `cases <passed>/<total>`.
//! The answer for a case is the JSON of bench/compare/segment.go's wordsJSON: [{"tag":…,"text":…}, …].

use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicUsize, Ordering::Relaxed};
use std::time::Instant;

use jieba_rs::Jieba;

struct Counting;

static ALLOCATED: AtomicUsize = AtomicUsize::new(0);
static LIVE: AtomicUsize = AtomicUsize::new(0);

// SAFETY: every call is passed on to the system allocator unchanged; only counters are added.
unsafe impl GlobalAlloc for Counting {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 {
        ALLOCATED.fetch_add(l.size(), Relaxed);
        LIVE.fetch_add(l.size(), Relaxed);
        unsafe { System.alloc(l) }
    }
    unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
        LIVE.fetch_sub(l.size(), Relaxed);
        unsafe { System.dealloc(p, l) }
    }
    unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
        ALLOCATED.fetch_add(n, Relaxed);
        LIVE.fetch_add(n, Relaxed);
        LIVE.fetch_sub(l.size(), Relaxed);
        unsafe { System.realloc(p, l, n) }
    }
}

#[global_allocator]
static A: Counting = Counting;

struct Case {
    value: String,
    want: serde_json::Value,
}

// The cases bench/compare gives the part 中文词性: segment-words.json with language zh or cmn and part_of_speech.
fn cases() -> Vec<Case> {
    let raw = std::fs::read_to_string("../../tests/cases/segment-words.json").expect("tests/cases/segment-words.json");
    let f: serde_json::Value = serde_json::from_str(&raw).expect("segment-words.json");
    f["cases"]
        .as_array()
        .expect("cases")
        .iter()
        .filter(|c| {
            let p = &c["params"];
            matches!(p["language"].as_str(), Some("zh" | "cmn")) && p["part_of_speech"].as_bool() == Some(true)
        })
        .map(|c| Case { value: c["value"].as_str().expect("value").to_string(), want: c["words"].clone() })
        .collect()
}

fn cpu_ns() -> u64 {
    // SAFETY: getrusage writes into the zeroed struct it is given.
    unsafe {
        let mut u: libc::rusage = std::mem::zeroed();
        libc::getrusage(libc::RUSAGE_SELF, &mut u);
        let t = |v: libc::timeval| v.tv_sec as u64 * 1_000_000_000 + v.tv_usec as u64 * 1000;
        t(u.ru_utime) + t(u.ru_stime)
    }
}

fn words(j: &Jieba, v: &str) -> serde_json::Value {
    j.tag(v, true).iter().map(|t| serde_json::json!({"text": t.word, "tag": t.tag})).collect()
}

fn main() {
    let base = LIVE.load(Relaxed);
    // jieba 0.42.1's dict.txt, which bench/compare also gives the Go candidates; jieba-rs 0.11.0 bundles a copy
    // that differs from it in a few lines.
    let dict = std::fs::File::open("../../data/jieba/sources/dict.txt").expect("data/jieba/sources/dict.txt");
    let j = Jieba::with_dict(&mut std::io::BufReader::new(dict)).expect("dict.txt");
    let cs = cases();
    let mut passed = 0;
    for c in &cs {
        let got = words(&j, &c.value);
        if got == c.want {
            passed += 1;
        } else {
            eprintln!("wrong {:?}: got {got}, want {}", c.value, c.want);
        }
    }
    let count: usize = std::env::var("GEARBENCH_COUNT").ok().and_then(|v| v.parse().ok()).unwrap_or(5);
    for _ in 0..count {
        let (mut n, a0, c0, t0) = (0u64, ALLOCATED.load(Relaxed), cpu_ns(), Instant::now());
        while t0.elapsed().as_millis() < 1000 {
            for c in &cs {
                std::hint::black_box(j.tag(&c.value, true));
            }
            n += cs.len() as u64;
        }
        let (wall, cpu, alloc) = (t0.elapsed().as_nanos() as f64, (cpu_ns() - c0) as f64, (ALLOCATED.load(Relaxed) - a0) as f64);
        println!("value {:.1} {:.1} {:.1}", wall / n as f64, cpu / n as f64, alloc / n as f64);
    }
    let total = cs.len();
    if std::env::var("GEARBENCH_MEM").as_deref() == Ok("1") {
        drop(cs);
        println!("mem {}", LIVE.load(Relaxed) - base);
    }
    std::hint::black_box(&j);
    println!("cases {passed}/{total}");
}
