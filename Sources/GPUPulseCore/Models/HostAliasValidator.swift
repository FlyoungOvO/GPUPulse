import Foundation

public enum HostAliasValidator {
    private static let allowedCharacters = CharacterSet.alphanumerics
        .union(CharacterSet(charactersIn: "._-@"))

    public static func normalized(_ rawValue: String) -> String? {
        let value = rawValue.trimmingCharacters(in: .whitespacesAndNewlines)

        guard !value.isEmpty,
              value.count <= 253,
              value.first != "-",
              value.unicodeScalars.allSatisfy({ allowedCharacters.contains($0) })
        else {
            return nil
        }

        return value
    }
}
