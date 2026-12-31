// Enumerate requests locally. Never use trace IDs as menu text, paths or log output.
// A download can contain multiple entries and an OTLP batch can itself have
// several trace IDs. Do not join separate entries, even when their IDs match.
export function traceChoices(input) {
  const wrapped = Array.isArray(input?.data)
  const entries = wrapped ? input.data : [input]
  const choices = []
  let total = 0
  for (const [entry, item] of entries.entries()) {
    const resources = item?.result?.resourceSpans ?? item?.resourceSpans
    if (!Array.isArray(resources))
      throw Error(
        'Expected OTLP JSON or a Jaeger v3 result containing resourceSpans. For legacy JSON, use Download Trace (OTLP JSON).',
      )
    const byID = new Map()
    for (const resource of resources) {
      for (const scope of resource.scopeSpans || []) {
        for (const span of scope.spans || []) {
          if (++total > 50000) throw Error('Split the input into traces under 50000 spans.')
          const id = span.traceId
          if (typeof id !== 'string' || !id) throw Error('Missing span identity in trace.')
          let choice = byID.get(id)
          if (!choice) {
            choice = { resources, entry, id, spans: 0, errors: 0 }
            byID.set(id, choice)
            choices.push(choice)
          }
          choice.spans++
          if (span.status?.code === 2 || span.status?.code === 'STATUS_CODE_ERROR') choice.errors++
        }
      }
    }
    if (!byID.size) throw Error('No spans in input.')
  }
  if (!choices.length) throw Error('No spans in input.')
  return choices
}

export function selectTrace(choices, number) {
  if (number == null && choices.length > 1)
    throw Error(
      'Found ' +
        choices.length +
        ' traces. Use --list to inspect them and --trace 1 to choose the first.',
    )
  if ((number != null && !/^[1-9]\d*$/.test(number)) || !choices[(number ?? 1) - 1])
    throw Error('Choose a trace number from 1 to ' + choices.length + '.')
  return choices[(number ?? 1) - 1]
}
