import json

with open('internal/seed/json/store-translations.json','r',encoding='utf-8') as f:
    data = json.load(f)

targets = {2, 3, 5}
for t in data:
    if t['product_id'] in targets:
        print(f"  id={t['product_id']} locale={t['locale']} name='{t['name']}' desc='{t['description'][:60] if t['description'] else '(empty)'}'")

# Also check entries that have non-empty English name
with open('internal/seed/json/corrected-stores.json','r',encoding='utf-8') as f:
    cs = json.load(f)

print("\n--- First 5 corrected stores ---")
for c in cs[:5]:
    print(f"  id={c['id']} subcat={c['subcategory_id']} name_ar='{c['default_name']}'")
