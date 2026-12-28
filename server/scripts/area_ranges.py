"""Makes area/ranges.csv.gz: which district of Bangladesh an internet address is used in, roughly.

The source is DB-IP's free city list (CC BY 4.0), as packed on npm. To refresh it, from server/:

    npm pack @ip-location-db/dbip-city-mmdb && tar xzf ip-location-db-*.tgz && pip install maxminddb
    python3 scripts/area_ranges.py package/dbip-city-ipv4.mmdb package/dbip-city-ipv6.mmdb

Each line is the first address, the last address and the district. A town that could be in several districts keeps only
its division, written with a ~ in front.
"""

import collections
import gzip
import json
import pathlib
import re
import sys

import maxminddb

SERVER = pathlib.Path(__file__).resolve().parent.parent
DATA = SERVER / "database/seeders/data"

# Towns and older spellings, with the district as the profile form spells it.
TOWNS = {
    "ashuganjcity": "Brahmanbaria",
    "ashulia": "Dhaka",
    "azimpur": "Dhaka",
    "barisal": "Barishal",
    "bera": "Pabna",
    "bhairabbazar": "Kishoreganj",
    "bhanga": "Faridpur",
    "bhatara": "Dhaka",
    "bheramara": "Kushtia",
    "bhuapur": "Tangail",
    "bogra": "Bogura",
    "borguna": "Barguna",
    "brahmanbariasadar": "Brahmanbaria",
    "chapainawabganj": "Chapai Nawabganj",
    "chittagong": "Chattogram",
    "comilla": "Cumilla",
    "coxsbazaar": "Cox's Bazar",
    "coxsbazar": "Cox's Bazar",
    "daudkandi": "Cumilla",
    "dohar": "Dhaka",
    "fatullah": "Narayanganj",
    "gafargaon": "Mymensingh",
    "greenmodeltown": "Dhaka",
    "hajiganj": "Chandpur",
    "hathazari": "Chattogram",
    "ishwardi": "Pabna",
    "jaipurhat": "Joypurhat",
    "jessore": "Jashore",
    "jhalokati": "Jhalokathi",
    "jhenida": "Jhenaidah",
    "kafrul": "Dhaka",
    "keraniganj": "Dhaka",
    "kesabpur": "Jashore",
    "khagrachari": "Khagrachhari",
    "kishorganj": "Kishoreganj",
    "laksham": "Cumilla",
    "lakshmipur": "Lakshmipur",
    "laksmipur": "Lakshmipur",
    "maijdi": "Noakhali",
    "matuail": "Dhaka",
    "maulavibazar": "Moulvibazar",
    "maulvibazar": "Moulvibazar",
    "muktagacha": "Mymensingh",
    "mymensinghsadar": "Mymensingh",
    "nabinagar": "Brahmanbaria",
    "nalchiti": "Jhalokathi",
    "nawabchar": "Dhaka",
    "nawabganj": "Chapai Nawabganj",
    "netrakona": "Netrokona",
    "palang": "Shariatpur",
    "paltan": "Dhaka",
    "phultala": "Khulna",
    "puthia": "Rajshahi",
    "ramganj": "Lakshmipur",
    "rangpurcity": "Rangpur",
    "raojan": "Chattogram",
    "sakhipur": "Tangail",
    "sarishabari": "Jamalpur",
    "satkania": "Chattogram",
    "savarupazila": "Dhaka",
    "shahzadpur": "Sirajganj",
    "sonargaon": "Narayanganj",
    "tongi": "Gazipur",
    "trishal": "Mymensingh",
    "tungipara": "Gopalganj",
}
DIVISIONS = {
    "barisal": "Barishal", "barishal": "Barishal", "chittagong": "Chattogram", "dhaka": "Dhaka", "khulna": "Khulna",
    "mymensingh": "Mymensingh", "rajshahi": "Rajshahi", "rangpur": "Rangpur", "sylhet": "Sylhet",
}


def plain(name):
    return re.sub(r"[^a-z]", "", name.lower())


source = (SERVER / "handlers/profile/profile.go").read_text()
known = re.findall(r'"([^"]+)"', source[source.index("var Districts = ") :].split("}")[0])
names = {plain(n): n for n in known} | TOWNS
districts = json.loads((DATA / "districts.json").read_text())["districts"]
name_of = {d["slug"]: names[plain(d["name_en"])] for d in districts}
division_of = {d["slug"]: DIVISIONS[plain(d["division"])] for d in districts}
upazilas = collections.defaultdict(set)
for u in json.loads((DATA / "upazilas.json").read_text())["upazilas"]:
    upazilas[plain(u["name_en"])].add(u["district"])


def place(state, city):
    division = DIVISIONS.get(plain(state.replace(" Division", "")))
    town = plain(re.sub(r"\s*\(.*\)", "", city))
    for key in (town, re.sub("(upazila|sadar|district)$", "", town)):
        if key in names:
            return names[key]
        found = upazilas.get(key, set())
        if len(found) > 1:
            found = {d for d in found if division_of[d] == division}
        if len(found) == 1:
            return name_of[next(iter(found))]
    return "~" + division if division else None


merged = []
for path in sys.argv[1:]:
    ranges = []
    with maxminddb.open_database(path) as reader:
        for network, at in reader:
            if at.get("country_code") == "BD" and (where := place(at.get("state1") or "", at.get("city") or "")):
                ranges.append((network[0], network[-1], where))
    last = None
    for first, end, where in sorted(ranges, key=lambda r: r[0]):
        if last and last[2] == where and int(last[1]) + 1 == int(first):
            last[1] = end
        else:
            last = [first, end, where]
            merged.append(last)

text = "".join(f"{first},{end},{where}\n" for first, end, where in merged)
(SERVER / "area/ranges.csv.gz").write_bytes(gzip.compress(text.encode(), 9, mtime=0))
print(len(merged), "ranges")
