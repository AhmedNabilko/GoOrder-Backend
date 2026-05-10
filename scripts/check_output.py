import json, re

with open('internal/seed/json/stores.json', 'r', encoding='utf-8') as f:
    stores = json.load(f)

# Check English descriptions for Arabic characters
issues = 0
for s in stores:
    desc = s.get('description_en', '')
    if re.search(r'[\u0600-\u06FF\u0750-\u077F\u08A0-\u08FF]', desc):
        print(f'MIXED desc_en: {s["name_en"]} ({s["name_ar"]})')
        print(f'  desc_en: {desc[:120]}')
        print(f'  desc_ar: {s.get("description_ar","")[:120]}')
        print()
        issues += 1

print(f'Total entries with Arabic in description_en: {issues}')
print(f'Total stores: {len(stores)}')

# Count by category
from collections import Counter
cats = Counter(s['category'] for s in stores)
print('\nCategory distribution:')
for cat, count in cats.most_common():
    print(f'  {cat}: {count}')
