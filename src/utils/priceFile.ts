import * as XLSX from 'xlsx'

export type PriceDict = Record<string, number>

const normalizeText = (value: unknown) => String(value ?? '').toLowerCase().trim()

const buildKey = (customer: unknown, product: unknown, specification: unknown) => {
  const c = normalizeText(customer)
  const p = normalizeText(product)
  const s = normalizeText(specification)
  if (!c || !p) return ''
  return `${c}|${p}|${s}`
}

const headerAliases = {
  customer: ['customer', 'customer_name', '客户', '客户名称', '客户名'],
  product: ['product', 'product_name', '产品', '产品名称', '品名'],
  specification: ['specification', 'spec', '规格', '规格型号', '型号'],
  price: ['price', 'unit_price', '单价', '报价', '价格']
}

const findHeaderIndex = (headers: string[], aliases: string[]) => {
  return headers.findIndex(header => aliases.includes(normalizeText(header)))
}

const parseCsvLine = (line: string) => {
  const result: string[] = []
  let current = ''
  let inQuotes = false

  for (let i = 0; i < line.length; i++) {
    const char = line[i]
    const nextChar = line[i + 1]

    if (char === '"' && inQuotes && nextChar === '"') {
      current += '"'
      i++
      continue
    }

    if (char === '"') {
      inQuotes = !inQuotes
      continue
    }

    if (char === ',' && !inQuotes) {
      result.push(current.trim())
      current = ''
      continue
    }

    current += char
  }

  result.push(current.trim())
  return result
}

const rowsToDict = (rows: unknown[][]) => {
  const usefulRows = rows.filter(row => row.some(cell => String(cell ?? '').trim()))
  if (usefulRows.length < 2) return {}

  const headerRow = usefulRows[0]
  if (!headerRow) return {}
  const headers = headerRow.map(cell => String(cell ?? '').trim())
  const idxC = findHeaderIndex(headers, headerAliases.customer)
  const idxP = findHeaderIndex(headers, headerAliases.product)
  const idxS = findHeaderIndex(headers, headerAliases.specification)
  const idxPrice = findHeaderIndex(headers, headerAliases.price)

  if (idxC < 0 || idxP < 0 || idxPrice < 0) {
    throw new Error('报价文件缺少客户名称、产品名称或单价表头')
  }

  const dict: PriceDict = {}
  for (let i = 1; i < usefulRows.length; i++) {
    const row = usefulRows[i]
    if (!row) continue
    const key = buildKey(row[idxC], row[idxP], idxS >= 0 ? row[idxS] : '')
    const price = Number(row[idxPrice])
    if (key && Number.isFinite(price) && price >= 0) {
      dict[key] = price
    }
  }

  return dict
}

const objectToDict = (obj: Record<string, unknown>) => {
  const dict: PriceDict = {}
  Object.entries(obj).forEach(([key, value]) => {
    const price = Number(value)
    if (key.includes('|') && Number.isFinite(price) && price >= 0) {
      dict[normalizeText(key)] = price
    }
  })
  return dict
}

const parseJsonPriceFile = (text: string) => {
  const data = JSON.parse(text)
  if (Array.isArray(data)) {
    const headers = ['customer', 'product_name', 'specification', 'price']
    const rows = data.map(item => [
      item.customer ?? item.customer_name ?? item['客户名称'] ?? item['客户'],
      item.product_name ?? item.product ?? item['产品名称'] ?? item['产品'],
      item.specification ?? item.spec ?? item['规格型号'] ?? item['规格'],
      item.price ?? item.unit_price ?? item['单价'] ?? item['价格']
    ])
    return rowsToDict([headers, ...rows])
  }

  if (data && typeof data === 'object') {
    return objectToDict(data as Record<string, unknown>)
  }

  return {}
}

export const parsePriceFile = async (file: File) => {
  const lowerName = file.name.toLowerCase()

  if (lowerName.endsWith('.json')) {
    return parseJsonPriceFile(await file.text())
  }

  if (lowerName.endsWith('.csv')) {
    const text = await file.text()
    const rows = text.split(/\r?\n/).filter(line => line.trim()).map(parseCsvLine)
    return rowsToDict(rows)
  }

  if (lowerName.endsWith('.xlsx') || lowerName.endsWith('.xls')) {
    const buffer = await file.arrayBuffer()
    const workbook = XLSX.read(buffer, { type: 'array' })
    const firstSheetName = workbook.SheetNames[0]
    if (!firstSheetName) return {}
    const sheet = workbook.Sheets[firstSheetName]
    if (!sheet) return {}
    const rows = XLSX.utils.sheet_to_json<unknown[]>(sheet, { header: 1, defval: '' })
    return rowsToDict(rows)
  }

  throw new Error('不支持的报价文件格式')
}
