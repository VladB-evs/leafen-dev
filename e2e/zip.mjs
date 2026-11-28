// A ZIP file made in memory, its files stored as they are (no compression),
// for a walk that imports an archive it writes itself.

import { crc32 } from 'node:zlib'

// 1980-01-01 00:00 in the MS-DOS time and date a ZIP keeps.
const dosTime = 0
const dosDate = (1 << 5) | 1
// The file names are UTF-8.
const utf8Names = 0x0800

/** A ZIP holding each { name, data } in turn, data a Buffer or a string. */
export function zipFiles(files) {
  const records = []
  const directory = []
  let offset = 0
  for (const { name, data } of files) {
    const body = Buffer.isBuffer(data) ? data : Buffer.from(data, 'utf8')
    const path = Buffer.from(name, 'utf8')
    const sum = crc32(body)
    const local = Buffer.alloc(30)
    local.writeUInt32LE(0x04034b50, 0)
    local.writeUInt16LE(20, 4)
    local.writeUInt16LE(utf8Names, 6)
    local.writeUInt16LE(0, 8)
    local.writeUInt16LE(dosTime, 10)
    local.writeUInt16LE(dosDate, 12)
    local.writeUInt32LE(sum, 14)
    local.writeUInt32LE(body.length, 18)
    local.writeUInt32LE(body.length, 22)
    local.writeUInt16LE(path.length, 26)
    records.push(local, path, body)
    const central = Buffer.alloc(46)
    central.writeUInt32LE(0x02014b50, 0)
    central.writeUInt16LE(20, 4)
    central.writeUInt16LE(20, 6)
    central.writeUInt16LE(utf8Names, 8)
    central.writeUInt16LE(0, 10)
    central.writeUInt16LE(dosTime, 12)
    central.writeUInt16LE(dosDate, 14)
    central.writeUInt32LE(sum, 16)
    central.writeUInt32LE(body.length, 20)
    central.writeUInt32LE(body.length, 24)
    central.writeUInt16LE(path.length, 28)
    central.writeUInt32LE(offset, 42)
    directory.push(central, path)
    offset += local.length + path.length + body.length
  }
  const size = directory.reduce((total, part) => total + part.length, 0)
  const end = Buffer.alloc(22)
  end.writeUInt32LE(0x06054b50, 0)
  end.writeUInt16LE(files.length, 8)
  end.writeUInt16LE(files.length, 10)
  end.writeUInt32LE(size, 12)
  end.writeUInt32LE(offset, 16)
  return Buffer.concat([...records, ...directory, end])
}
