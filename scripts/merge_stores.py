import json
import os

BASE = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'internal', 'seed', 'json')

def load_json(name):
    with open(os.path.join(BASE, name), 'r', encoding='utf-8') as f:
        return json.load(f)

def main():
    parent_cats = load_json('corrected-parent-categories.json')
    sub_cats = load_json('corrected-sub-categories.json')
    corrected_stores = load_json('corrected-stores.json')
    translations = load_json('store-translations.json')
    existing_stores = load_json('stores.json')

    parent_map = {p['id']: p['default_name'] for p in parent_cats}
    subcat_map = {s['id']: s for s in sub_cats}

    # Build translations map: product_id -> {en: {name, description, location}, ar: {...}}
    trans_map = {}
    for t in translations:
        pid = t['product_id']
        loc = t['locale']
        trans_map.setdefault(pid, {})[loc] = {
            'name': t.get('name', '') or '',
            'subtitle': t.get('subtitle', '') or '',
            'description': t.get('description', '') or '',
            'location': t.get('location', '') or '',
        }

    # Existing stores by Arabic name (preserves mall etc.)
    existing_by_ar = {}
    for s in existing_stores:
        ar = (s.get('name_ar') or '').strip()
        if ar:
            existing_by_ar.setdefault(ar, s)

    seen = set()
    output = []

    for cs in corrected_stores:
        name_ar = (cs.get('default_name') or '').strip()
        if not name_ar or name_ar in seen:
            continue
        seen.add(name_ar)

        store_id = cs.get('id')
        subcat_id = cs.get('subcategory_id')

        # Resolve category: parent category name via subcategory_id
        category = ''
        if subcat_id and subcat_id in subcat_map:
            sc = subcat_map[subcat_id]
            cat_id = sc.get('category_id')
            if cat_id and cat_id in parent_map:
                category = parent_map[cat_id]
            else:
                category = sc.get('name', '')

        trans_en = trans_map.get(store_id, {}).get('en', {})
        trans_ar = trans_map.get(store_id, {}).get('ar', {})
        existing = existing_by_ar.get(name_ar, {})

        # name_en: prefer existing (proper cased) > translation (slug)
        name_en = existing.get('name_en', '') or trans_en.get('name', '') or ''

        # description_en: prefer existing > translation
        desc_en = existing.get('description_en', '') or trans_en.get('description', '') or ''
        # description_ar: translation > corrected default
        desc_ar = trans_ar.get('description', '') or cs.get('default_description', '') or ''

        # address: ar translation location > corrected default_location
        address = trans_ar.get('location', '') or cs.get('default_location', '') or ''

        # phone: corrected > existing
        phone = cs.get('default_phone', '') or existing.get('phone', '') or ''
        # map: corrected > existing
        map_url = cs.get('default_map', '') or existing.get('map_url', '') or ''

        # Social links: corrected > existing
        website = cs.get('default_website_link', '') or existing.get('website', '') or ''
        instagram = cs.get('default_insta_link', '') or existing.get('instagram', '') or ''
        facebook = cs.get('default_fb_link', '') or existing.get('facebook', '') or ''

        # Mall: only from existing (corrected-stores has mall_id, not mall name)
        mall = existing.get('mall', '') or ''

        entry = {
            'category': category,
            'name_en': name_en,
            'name_ar': name_ar,
            'description_en': desc_en,
            'description_ar': desc_ar,
            'address': address,
            'map_url': map_url,
            'phone': phone,
            'website': website,
            'instagram': instagram,
            'facebook': facebook,
            'mall': mall,
        }
        output.append(entry)

    # Write output
    out_path = os.path.join(BASE, 'stores.json')
    with open(out_path, 'w', encoding='utf-8') as f:
        json.dump(output, f, ensure_ascii=False, indent=4)

    # Report
    matched_count = sum(1 for cs in corrected_stores if existing_by_ar.get((cs.get('default_name') or '').strip()))
    print(f"Generated {len(output)} stores")
    print(f"Duplicates skipped: {len(corrected_stores) - len(seen)}")
    print(f"Matched to existing: {matched_count}")
    print(f"New from corrected-stores: {len(output) - matched_count}")

if __name__ == '__main__':
    main()
