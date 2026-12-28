// Finds the faces in a picture with macOS's Vision: for each, the pupils in
// pixels from the top left, and how far it is turned and tilted, in degrees.
import Foundation
import ImageIO
import Vision

guard CommandLine.arguments.count == 2,
  let source = CGImageSourceCreateWithURL(URL(fileURLWithPath: CommandLine.arguments[1]) as CFURL, nil),
  let image = CGImageSourceCreateImageAtIndex(source, 0, nil)
else {
  FileHandle.standardError.write("usage: face.swift <picture>\n".data(using: .utf8)!)
  exit(1)
}
let size = CGSize(width: image.width, height: image.height)
let request = VNDetectFaceLandmarksRequest()
try VNImageRequestHandler(cgImage: image).perform([request])

func middle(_ region: VNFaceLandmarkRegion2D?) -> [Double]? {
  guard let points = region?.pointsInImage(imageSize: size), !points.isEmpty else { return nil }
  let n = Double(points.count)
  return [points.reduce(0) { $0 + $1.x } / n, size.height - points.reduce(0) { $0 + $1.y } / n]
}
let degrees = { (radians: NSNumber?) in (radians?.doubleValue ?? 0) * 180 / .pi }
let faces = (request.results ?? []).map { face -> [String: Any] in
  let eyes = [face.landmarks?.leftPupil, face.landmarks?.rightPupil].compactMap(middle)
  return ["eyes": eyes, "turned": degrees(face.yaw), "tilted": degrees(face.roll)]
}
print(String(data: try JSONSerialization.data(withJSONObject: faces), encoding: .utf8)!)
