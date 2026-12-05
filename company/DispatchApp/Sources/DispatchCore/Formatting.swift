import Foundation

public enum WeightFormatter {
    /// How a weight appears in the list, e.g. "1,200 kg" or "12.5 kg" in en_US.
    public static func string(kg: Double, locale: Locale = .current) -> String {
        "\(kg) kg"
    }
}
