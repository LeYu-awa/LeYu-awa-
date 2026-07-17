# Debug Session: plan-quantity-jump

Status: [OPEN]

## Scope
Only investigate and fix the quantity input and save flow for the production scheduling plan page. Do not modify unrelated page logic.

## Symptom
After manually entering a planned quantity, the value changes automatically. After submit/save, the stored number differs from the entered number.

## Hypotheses
1. Quantity input handlers or watchers normalize/convert the value during editing.
2. Save payload construction reads a stale, derived, or incorrect field instead of the edited value.
3. Reactive row/date/shift objects share references and overwrite edited values.
4. Numeric conversion before save changes the original input, such as parseInt/Number/rounding/unit conversion.
5. Display/edit fields are inconsistent, so the saved field is not the current input field.

## Evidence Log
Pending code inspection and instrumentation planning.
