# PHASE 3 — Fields, Records, and Separators

AWK is the king of structured text because it understands what a "field" and a "record" are.

### $0, $1, $2, ...
- `$0`: The entire current line.
- `$1`: The first field.
- `$2`: The second field.
- `$NF`: The **last** field (Number of Fields).

```bash
echo "Luke Smith minimalism" | awk '{print $1, $3}'
# Output: Luke minimalism
```

### Built-in variables: NF and NR
- **NF**: Number of Fields in the current record.
- **NR**: Number of Records processed so far (the line number).

```bash
awk '{print NR, NF, $0}' file.txt
# Prints line number, number of words, and the line itself.
```

### Separators: FS, RS, OFS, ORS
This is where you gain control:
- **FS** (Field Separator): Default is whitespace. Change it for CSVs.
- **RS** (Record Separator): Default is newline `\n`.
- **OFS** (Output Field Separator): What AWK puts between fields when you use a comma in `print`. Default is a space.
- **ORS** (Output Record Separator): What AWK puts at the end of every `print`. Default is a newline.

### Why does this exist?
It exists because data comes in different shapes. Not everything is space-separated. Some things are comma-separated (CSV), some are colon-separated (`/etc/passwd`).

### Why is it done this way?
It’s done this way to make formatting trivial. If you want to convert a colon-separated file to a comma-separated one, it’s a one-liner:
```bash
awk 'BEGIN{FS=":"; OFS=","} {$1=$1; print}' /etc/passwd
```
(The `$1=$1` trick forces AWK to rebuild `$0` using the new `OFS`).

### Why should you care?
Because most "data cleanup" is just changing separators. AWK makes this declarative instead of procedural.

### Why text-as-records works so well
It maps perfectly to how we think about data. A CSV is a collection of records. A log file is a collection of records. AWK just formalizes that intuition.

### When this is a bad idea
Don't use AWK for "true" CSV parsing if your fields contain escaped commas or newlines. AWK's `FS` is a simple string or regex; it doesn't understand the complex quoting rules of RFC 4180 CSVs. Use a real CSV parser for that.
