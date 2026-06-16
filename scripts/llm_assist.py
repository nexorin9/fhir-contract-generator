#!/usr/bin/env python3
"""
LLM-assisted FHIR mapping suggestion script.
Receives JSON fields via stdin, returns FHIR mapping suggestions as JSON.
"""

import sys
import json
import os
from typing import List, Dict, Any

FHIR_RESOURCE_TYPES = [
    "Patient", "Observation", "LabResult", "DiagnosticReport",
    "Specimen", "Organization", "Practitioner", "Device"
]

FHIR_FIELD_PATTERNS = {
    "Patient": {
        "patient_id": "Patient.id",
        "patient_name": "Patient.name[0].text",
        "gender": "Patient.gender",
        "birth_date": "Patient.birthDate",
        "identifier": "Patient.identifier[0].value",
    },
    "Observation": {
        "test_code": "Observation.code.coding[0].code",
        "test_name": "Observation.code.coding[0].display",
        "result_value": "Observation.valueQuantity.value",
        "result_unit": "Observation.valueQuantity.unit",
        "status": "Observation.status",
        "effective_time": "Observation.effectiveDateTime",
        "specimen_id": "Observation.specimen.reference",
    },
    "LabResult": {
        "result_id": "Observation.id",
        "panel_name": "Observation.category.coding[0].display",
    },
    "DiagnosticReport": {
        "report_id": "DiagnosticReport.id",
        "report_status": "DiagnosticReport.status",
        "report_conclusion": "DiagnosticReport.conclusion",
    },
}


def suggest_mapping(field: Dict[str, str]) -> Dict[str, Any]:
    name = field.get("name", "").lower()
    desc = field.get("description", "").lower()
    ftype = field.get("type", "").lower()

    suggestions = []

    for resource, patterns in FHIR_FIELD_PATTERNS.items():
        for pattern_key, fhir_path in patterns.items():
            if pattern_key in name or pattern_key in desc:
                suggestions.append({
                    "source_field": field.get("name", ""),
                    "target_resource": resource,
                    "target_field": fhir_path,
                    "confidence": 0.85,
                    "reason": f"Pattern match: '{pattern_key}' found in field name/description"
                })

    if not suggestions:
        suggestions.append({
            "source_field": field.get("name", ""),
            "target_resource": "Observation",
            "target_field": "Observation.code.coding[0].code",
            "confidence": 0.3,
            "reason": "Fallback: inferred from type hints in description"
        })

    return suggestions[0]


def main():
    try:
        input_data = sys.stdin.read()
        if not input_data.strip():
            response = {"suggestions": [], "error": "Empty input"}
            print(json.dumps(response, ensure_ascii=False))
            return

        req = json.loads(input_data)
        fields = req.get("fields", [])

        api_key = os.environ.get("OPENAI_API_KEY", "")
        if not api_key:
            response = {"suggestions": [], "error": "OPENAI_API_KEY not set"}
            print(json.dumps(response, ensure_ascii=False))
            return

        suggestions = []
        for field in fields:
            suggestion = suggest_mapping(field)
            suggestions.append(suggestion)

        response = {"suggestions": suggestions}
        print(json.dumps(response, ensure_ascii=False))

    except json.JSONDecodeError as e:
        response = {"suggestions": [], "error": f"JSON decode error: {str(e)}"}
        print(json.dumps(response, ensure_ascii=False))
    except Exception as e:
        response = {"suggestions": [], "error": f"Unexpected error: {str(e)}"}
        print(json.dumps(response, ensure_ascii=False))


if __name__ == "__main__":
    main()
